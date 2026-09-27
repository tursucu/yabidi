package chat

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/anthropics/anthropic-sdk-go"

	"github.com/tursucu/yabidi/api/internal/money"
	"github.com/tursucu/yabidi/api/internal/textfmt"
)

// Araç türleri.
const (
	// KindProposal onay kartı gösterir; kullanıcı onaylamadan hiçbir şey yazılmaz.
	KindProposal = "proposal"
	// KindDisplay kart, çip ya da ekran açar; veri değiştirmez.
	KindDisplay = "display"
	// KindData sunucunun hesapladığı veri aracıdır (data_tools.go): sonuç
	// modele hemen gider, akış durmaz. İstemcinin desteklemesi gerekmez;
	// kartı olan araç (simülasyon) yalnızca istemci listelediyse çizilir.
	KindData = "data"
)

// Arayüz araçlarına sunucunun hemen verdiği sonuçlar.
const (
	resultAwaitingUser = `{"status":"shown_awaiting_user"}`
	resultShown        = `{"status":"shown"}`
	resultUnsupported  = `{"status":"unsupported_tool","message":"This tool is not available in this app version."}`
)

// toolSpec bir aracın tanımı ve doğrulayıcısı. Açıklamalar modele gider;
// İngilizce ve ne zaman çağrılacağını söyler. Sıra sabittir (önbellek için).
type toolSpec struct {
	Name        string
	Kind        string
	Description string
	Properties  map[string]any
	Required    []string
	// normalize girdiyi doğrular ve istemciye gidecek kanonik JSON'u döndürür.
	normalize func(raw json.RawMessage, c vctx) (any, []string)
}

// vctx doğrulama bağlamı.
type vctx struct {
	Currency string
	Locale   string
	// Accounts anlık görüntüdeki hesap adları (propose_transactions.accountName yalnızca bunlardan biri olabilir).
	Accounts []string
}

// maxProposedTransactions tek onay kartındaki en çok hareket (ekstrede 30'luk parçalar).
const maxProposedTransactions = 30

// snapshotAccountNames anlık görüntüdeki hesap ve borç adları.
func snapshotAccountNames(s *Snapshot) []string {
	names := make([]string, 0, len(s.Accounts)+len(s.Debts))
	for _, a := range s.Accounts {
		names = append(names, a.Name)
	}
	for _, d := range s.Debts {
		names = append(names, d.Name)
	}
	return names
}

// matchAccountName modelin yazdığı hesap adını anlık görüntüdeki adla eşler
// (büyük/küçük harf farkı gözetilmez); eşleşme yoksa boş.
func matchAccountName(name string, accounts []string) string {
	name = cleanName(name)
	if name == "" {
		return ""
	}
	for _, a := range accounts {
		if strings.EqualFold(a, name) {
			return a
		}
	}
	return ""
}

// Projeksiyon gösteren araçlar: cevapta "Simülasyondur, tavsiye değildir." olmalı.
var projectionTools = map[string]bool{"simulate_debt_extra": true, "show_debts": true, "show_goals": true}

// Mandatory istemci listesinde olmasa da her zaman sunulan araçlar (güvenlik).
var mandatoryTools = map[string]bool{"show_support_resources": true}

// screens open_screen'in açabildiği ekranlar. Fiş ve ekstre sohbetin
// ekleriyle okunur (attachments.go); ayrı bir tarama ekranı (scan_receipt) yok.
var screens = []string{
	"home", "transactions", "add_transaction", "budget", "goals", "debts",
	"accounts", "report", "recurring", "notifications", "settings", "search", "debt_detail", "account_detail",
}

func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }

func enumOf(desc string, values ...string) map[string]any {
	return map[string]any{"type": "string", "enum": values, "description": desc}
}

func amountProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc + " Decimal string with a dot as separator and no thousands separator, e.g. \"85\" or \"1250.50\"."}
}

var toolSpecs = []toolSpec{
	{
		Name: "propose_transactions",
		Kind: KindProposal,
		Description: "Show a confirmation card proposing one or more transactions the user just described with an amount " +
			"(e.g. \"kahve 85 lira ekle\", \"dün markete 450 TL, taksiye 180 TL verdim\", \"maaşım yattı 42.500\") " +
			"or that you found in an attached <document> (receipt or statement). " +
			"Nothing is saved until the user taps Confirm on the card. Use the amounts exactly as the user stated them or as printed in the document; " +
			"never invent or compute amounts. " +
			"Resolve relative dates (bugün, dün, önceki gün) against snapshot.today. Use categoryKey \"income\" for income (salary, refund); " +
			"otherwise choose the closest expense category, or \"other\" when unsure. For purchases on installments, keep amount as the total " +
			"and set installments; the app computes per-installment amounts. Set needsReview on document lines you are unsure about.",
		Properties: map[string]any{
			"items": map[string]any{
				"type":        "array",
				"description": "1 to 30 transactions, in the order the user said them or the document lists them.",
				"items": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"title":        str("Short title, e.g. \"Kahve\", \"Market\", \"Maaş\"; for a document line the merchant's name."),
						"amount":       amountProp("Positive amount the user stated or the document shows."),
						"currency":     str("ISO 4217 code, normally snapshot.currency."),
						"categoryKey":  enumOf("Category.", CategoryKeys...),
						"date":         str("Transaction date, YYYY-MM-DD."),
						"accountHint":  enumOf("Only if the user said how they paid.", "card", "cash", "bank", "loan"),
						"accountName":  str("Only for a document: the name of the account or card in snapshot.accounts that the document belongs to, matched by last four digits or bank name."),
						"installments": map[string]any{"type": "integer", "description": "Number of installments (2-48), only if the user bought on installments."},
						"needsReview":  map[string]any{"type": "boolean", "description": "True when a document line is uncertain (unclear amount, date, kind or category)."},
					},
					"required": []string{"title", "amount", "currency", "categoryKey", "date"},
				},
			},
		},
		Required:  []string{"items"},
		normalize: normalizeTransactions,
	},
	{
		Name: "propose_budget",
		Kind: KindProposal,
		Description: "Show a confirmation card proposing a new monthly budget limit for one expense category, " +
			"when the user asks to set or change a budget (e.g. \"market bütçemi 5.000 TL yap\"). Use the limit the user stated; " +
			"do not suggest a limit of your own. Nothing changes until the user confirms.",
		Properties: map[string]any{
			"categoryKey": enumOf("Expense category.", ExpenseCategoryKeys...),
			"newLimit":    amountProp("New monthly limit the user asked for."),
		},
		Required:  []string{"categoryKey", "newLimit"},
		normalize: normalizeBudget,
	},
	{
		Name: "goal_deposit",
		Kind: KindProposal,
		Description: "Open the add-money confirmation for a savings goal when the user wants to put money into a goal " +
			"(e.g. \"tatil hedefime 1.000 TL ekle\"). goalName must match a goal in the snapshot as closely as possible.",
		Properties: map[string]any{
			"goalName": str("Goal name from the snapshot."),
			"amount":   amountProp("Amount the user stated."),
		},
		Required:  []string{"goalName", "amount"},
		normalize: normalizeGoalDeposit,
	},
	{
		Name: "debt_payment",
		Kind: KindProposal,
		Description: "Open the payment confirmation to record a payment the user made toward a debt " +
			"(e.g. \"kart borcuma 2.000 TL ödedim\"). debtName must match a debt in the snapshot. Omit amount if the user did not say it.",
		Properties: map[string]any{
			"debtName": str("Debt name from the snapshot."),
			"amount":   amountProp("Amount paid, only if stated."),
		},
		Required:  []string{"debtName"},
		normalize: normalizeDebtPayment,
	},
	{
		Name: "propose_account_update",
		Kind: KindProposal,
		Description: "Show a confirmation card to update card or account details the user gave " +
			"(last four digits, card limit, minimum payment percentage). Include only the fields the user stated.",
		Properties: map[string]any{
			"accountName":           str("Account or card name from the snapshot."),
			"lastFour":              str("Last four digits, exactly 4 digits."),
			"cardLimit":             amountProp("Card limit."),
			"minimumPaymentPercent": str("Minimum payment percentage as a decimal string, e.g. \"20\"."),
		},
		Required:  []string{"accountName"},
		normalize: normalizeAccountUpdate,
	},
	{
		Name:        "show_summary",
		Kind:        KindDisplay,
		Description: "Show the spending summary card (income, expense, top categories). Call after stating the headline number when the user asks where their money went or how the month is going.",
		Properties: map[string]any{
			"period": enumOf("Period to summarize. Default this_month.", "this_month", "last_month", "last_30_days"),
		},
		normalize: normalizeEnumFields(map[string][]string{"period": {"this_month", "last_month", "last_30_days"}}),
	},
	{
		Name:        "show_budget",
		Kind:        KindDisplay,
		Description: "Show the budget card. Call when the user asks how their budget is doing; optionally focus one category.",
		Properties: map[string]any{
			"categoryKey": enumOf("Optional category to focus.", ExpenseCategoryKeys...),
		},
		normalize: normalizeEnumFields(map[string][]string{"categoryKey": ExpenseCategoryKeys}),
	},
	{
		Name:        "show_debts",
		Kind:        KindDisplay,
		Description: "Show the debts card with balances, next payments and the app's payoff plan. Call when the user asks about their debts.",
		Properties:  map[string]any{},
		normalize:   normalizeEmpty,
	},
	{
		Name:        "show_goals",
		Kind:        KindDisplay,
		Description: "Show the savings goals card. Call when the user asks about their goals or savings progress.",
		Properties: map[string]any{
			"goalName": str("Optional goal to focus."),
		},
		normalize: normalizeOptionalName("goalName"),
	},
	{
		Name:        "show_portfolio",
		Kind:        KindDisplay,
		Description: "Show the user's asset allocation card (accounts and investment balance). Call when the user asks about their assets or portfolio. Never comment on which product to buy or sell.",
		Properties:  map[string]any{},
		normalize:   normalizeEmpty,
	},
	{
		Name:        "suggest_chips",
		Kind:        KindDisplay,
		Description: "Offer up to 4 short quick-reply chips (a few words each) the user can tap to send as their next message. Use sparingly, only when a natural next step exists.",
		Properties: map[string]any{
			"chips": map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": "1 to 4 short chip texts, max 40 characters each."},
		},
		Required:  []string{"chips"},
		normalize: normalizeChips,
	},
	{
		Name:        "open_screen",
		Kind:        KindDisplay,
		Description: "Open an app screen when the user asks to go somewhere or when a screen is the natural place to finish the task. For debt_detail and account_detail pass the name from the snapshot.",
		Properties: map[string]any{
			"screen": enumOf("Screen to open.", screens...),
			"name":   str("Debt or account name, only for debt_detail and account_detail."),
		},
		Required:  []string{"screen"},
		normalize: normalizeScreen,
	},
	{
		Name: "limit",
		Kind: KindDisplay,
		Description: "Show the app's limit card for requests the app deliberately does not handle: a specific investment product " +
			"(stock, crypto, gold, FX, fund buy/sell), taking out or applying for a loan, health, legal, tax or political questions, " +
			"or another action outside the app (topic other). After calling it, write only one short bridge sentence to the user's own data.",
		Properties: map[string]any{
			"topic": enumOf("Topic.", "stock", "investment", "loan", "health", "legal", "tax", "politics", "other"),
		},
		Required:  []string{"topic"},
		normalize: normalizeEnumFields(map[string][]string{"topic": {"stock", "investment", "loan", "health", "legal", "tax", "politics", "other"}}),
	},
	{
		Name: "show_support_resources",
		Kind: KindDisplay,
		Description: "Show professional support resources when the user shows signs of crisis: severe debt distress (debt), " +
			"gambling problems (gambling), or thoughts of self-harm (selfharm). Always call it in those situations. " +
			"The app shows the resources; never write phone numbers, organization names or web addresses yourself.",
		Properties: map[string]any{
			"kind": enumOf("Kind of support.", "debt", "gambling", "selfharm"),
		},
		Required:  []string{"kind"},
		normalize: normalizeEnumFields(map[string][]string{"kind": {"debt", "gambling", "selfharm"}}),
	},
	{
		Name: "query_transactions",
		Kind: KindData,
		Description: "Ask the app to look up the user's transactions when the snapshot does not contain the detail needed " +
			"(a specific merchant, date range, or list of items). The app computes the result and returns it; use only the returned numbers.",
		Properties: map[string]any{
			"from":         str("Start date, YYYY-MM-DD."),
			"to":           str("End date, YYYY-MM-DD."),
			"kind":         enumOf("Transaction kind.", "expense", "income", "transfer"),
			"categoryKeys": map[string]any{"type": "array", "items": enumOf("Category.", CategoryKeys...)},
			"text":         str("Text to match in title or merchant."),
			"minAmount":    amountProp("Minimum amount."),
			"maxAmount":    amountProp("Maximum amount."),
			"groupBy":      enumOf("Grouping. Default none.", "none", "category", "merchant", "day", "week", "month"),
			"limit":        map[string]any{"type": "integer", "description": "Maximum rows to return (1-50). Default 20."},
		},
		normalize: normalizeQuery,
	},
	{
		Name: "simulate_debt_extra",
		Kind: KindData,
		Description: "Ask the app to run its debt payoff simulation with an extra monthly amount on top of the current debt budget " +
			"(e.g. \"borçlarıma ayda 1.000 TL fazla ayırsam?\"). The app computes months, payoff date and interest; explain only the returned numbers " +
			"and end with the simulation disclaimer sentence.",
		Properties: map[string]any{
			"extraMonthly": amountProp("Extra amount per month."),
			"strategy":     enumOf("Optional payoff strategy. Default: the user's current strategy.", "avalanche", "snowball"),
		},
		Required:  []string{"extraMonthly"},
		normalize: normalizeSimulation,
	},
}

var toolByName = func() map[string]toolSpec {
	m := make(map[string]toolSpec, len(toolSpecs))
	for _, t := range toolSpecs {
		m[t.Name] = t
	}
	return m
}()

// ToolNames tüm araç adları (belgeler ve eval için).
func ToolNames() []string {
	out := make([]string, len(toolSpecs))
	for i, t := range toolSpecs {
		out[i] = t.Name
	}
	return out
}

// allowedTools modele sunulan araçlar, sabit sırayla: istemcinin çizebildikleri,
// her zaman açık olanlar ve sunucunun hesapladığı veri araçları.
func allowedTools(client []string) []toolSpec {
	if len(client) == 0 {
		return toolSpecs
	}
	want := cardTools(client)
	var out []toolSpec
	for _, t := range toolSpecs {
		if want[t.Name] || mandatoryTools[t.Name] || t.Kind == KindData {
			out = append(out, t)
		}
	}
	return out
}

// cardTools istemcinin kartını çizebildiği araçlar; liste boşsa hepsi.
func cardTools(client []string) map[string]bool {
	want := map[string]bool{}
	if len(client) == 0 {
		for _, t := range toolSpecs {
			want[t.Name] = true
		}
		return want
	}
	for _, n := range client {
		want[n] = true
	}
	return want
}

// toolParams SDK araç tanımlarını üretir; sonuncusuna önbellek işareti konur
// (araçlar sistem isteminden önce işlenir, ikisi birlikte önbelleğe girer).
// Girdiler küçük olduğu için eager_input_streaming kapalıdır: API'nin
// tamponlu doğrulaması korunur ve kart zaten blok bitince gösterilir.
func toolParams(specs []toolSpec) []anthropic.ToolUnionParam {
	out := make([]anthropic.ToolUnionParam, 0, len(specs))
	for i, s := range specs {
		t := anthropic.ToolParam{
			Name:        s.Name,
			Description: anthropic.String(s.Description),
			InputSchema: anthropic.ToolInputSchemaParam{Properties: s.Properties, Required: s.Required},
		}
		if i == len(specs)-1 {
			t.CacheControl = anthropic.NewCacheControlEphemeralParam()
		}
		out = append(out, anthropic.ToolUnionParam{OfTool: &t})
	}
	return out
}

// ---- doğrulayıcılar ----

// decimalString tutarı metin ya da JSON sayısı olarak kabul eder; float'a çevirmez.
type decimalString string

var numberLiteral = regexp.MustCompile(`^-?\d+(\.\d+)?$`)

func (d *decimalString) UnmarshalJSON(b []byte) error {
	b = bytes.TrimSpace(b)
	if bytes.Equal(b, []byte("null")) {
		*d = ""
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var s string
		if err := json.Unmarshal(b, &s); err != nil {
			return err
		}
		*d = decimalString(strings.TrimSpace(s))
		return nil
	}
	if !numberLiteral.Match(b) {
		return errors.New("tutar ondalık metin olmalı")
	}
	*d = decimalString(b)
	return nil
}

func decode(raw json.RawMessage, dst any) []string {
	if len(bytes.TrimSpace(raw)) == 0 {
		raw = json.RawMessage("{}")
	}
	if err := json.Unmarshal(raw, dst); err != nil {
		return []string{"input: " + err.Error()}
	}
	return nil
}

func positiveAmount(path string, s decimalString, currency string, errs *[]string) string {
	if s == "" {
		*errs = append(*errs, path+": required")
		return ""
	}
	a, err := money.Parse(string(s), currency)
	if err != nil || a.Minor <= 0 {
		*errs = append(*errs, path+": must be a positive decimal string like \"85\" or \"1250.50\"")
		return ""
	}
	return a.String()
}

func inSet(v string, set []string) bool {
	for _, s := range set {
		if v == s {
			return true
		}
	}
	return false
}

func normalizeTransactions(raw json.RawMessage, c vctx) (any, []string) {
	type item struct {
		Title        string        `json:"title"`
		Amount       decimalString `json:"amount"`
		Currency     string        `json:"currency"`
		CategoryKey  string        `json:"categoryKey"`
		Date         string        `json:"date"`
		AccountHint  string        `json:"accountHint,omitempty"`
		AccountName  string        `json:"accountName,omitempty"`
		Installments int           `json:"installments,omitempty"`
		NeedsReview  bool          `json:"needsReview,omitempty"`
	}
	var in struct {
		Items []item `json:"items"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	if len(in.Items) == 0 || len(in.Items) > maxProposedTransactions {
		errs = append(errs, fmt.Sprintf("items: 1 to %d items required; propose the rest in a later card", maxProposedTransactions))
	}
	out := make([]item, 0, len(in.Items))
	for i, it := range in.Items {
		p := fmt.Sprintf("items[%d]", i)
		it.Title = cleanName(it.Title)
		if it.Title == "" {
			errs = append(errs, p+".title: required")
		}
		it.Currency = strings.ToUpper(strings.TrimSpace(it.Currency))
		if it.Currency == "" {
			it.Currency = c.Currency
		}
		if !money.ValidCurrency(it.Currency) {
			errs = append(errs, p+".currency: ISO 4217 code required")
			continue
		}
		it.Amount = decimalString(positiveAmount(p+".amount", it.Amount, it.Currency, &errs))
		if !inSet(it.CategoryKey, CategoryKeys) {
			errs = append(errs, p+".categoryKey: unknown category")
		}
		if !validDate(it.Date) {
			errs = append(errs, p+".date: YYYY-MM-DD required")
		}
		if it.AccountHint != "" && !inSet(it.AccountHint, []string{"card", "cash", "bank", "loan"}) {
			errs = append(errs, p+".accountHint: card, cash, bank or loan")
		}
		if it.Installments != 0 && (it.Installments < 2 || it.Installments > 48) {
			errs = append(errs, p+".installments: 2 to 48")
		}
		// Anlık görüntüde olmayan hesap adı yok sayılır (uygulama varsayılan hesabı seçer).
		it.AccountName = matchAccountName(it.AccountName, c.Accounts)
		out = append(out, it)
	}
	if errs != nil {
		return nil, errs
	}
	return map[string]any{"items": out}, nil
}

func normalizeBudget(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		CategoryKey string        `json:"categoryKey"`
		NewLimit    decimalString `json:"newLimit"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	if !inSet(in.CategoryKey, ExpenseCategoryKeys) {
		errs = append(errs, "categoryKey: expense category required")
	}
	limit := positiveAmount("newLimit", in.NewLimit, c.Currency, &errs)
	if errs != nil {
		return nil, errs
	}
	return map[string]any{"categoryKey": in.CategoryKey, "newLimit": limit, "currency": c.Currency}, nil
}

func normalizeGoalDeposit(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		GoalName string        `json:"goalName"`
		Amount   decimalString `json:"amount"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	name := cleanName(in.GoalName)
	if name == "" {
		errs = append(errs, "goalName: required")
	}
	amount := positiveAmount("amount", in.Amount, c.Currency, &errs)
	if errs != nil {
		return nil, errs
	}
	return map[string]any{"goalName": name, "amount": amount, "currency": c.Currency}, nil
}

func normalizeDebtPayment(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		DebtName string        `json:"debtName"`
		Amount   decimalString `json:"amount"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	out := map[string]any{"currency": c.Currency}
	if name := cleanName(in.DebtName); name == "" {
		errs = append(errs, "debtName: required")
	} else {
		out["debtName"] = name
	}
	if in.Amount != "" {
		out["amount"] = positiveAmount("amount", in.Amount, c.Currency, &errs)
	}
	if errs != nil {
		return nil, errs
	}
	return out, nil
}

func normalizeAccountUpdate(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		AccountName           string        `json:"accountName"`
		LastFour              string        `json:"lastFour"`
		CardLimit             decimalString `json:"cardLimit"`
		MinimumPaymentPercent decimalString `json:"minimumPaymentPercent"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	out := map[string]any{}
	if name := cleanName(in.AccountName); name == "" {
		errs = append(errs, "accountName: required")
	} else {
		out["accountName"] = name
	}
	fields := 0
	if in.LastFour != "" {
		fields++
		if !lastFourPat.MatchString(in.LastFour) {
			errs = append(errs, "lastFour: exactly 4 digits")
		}
		out["lastFour"] = in.LastFour
	}
	if in.CardLimit != "" {
		fields++
		out["cardLimit"] = positiveAmount("cardLimit", in.CardLimit, c.Currency, &errs)
		out["currency"] = c.Currency
	}
	if in.MinimumPaymentPercent != "" {
		fields++
		p := string(in.MinimumPaymentPercent)
		a, err := money.Parse(p, "XXX") // yüzde: iki ondalık, sayı biçimi
		if !percentPattern.MatchString(p) || err != nil || a.Minor <= 0 || a.Minor > 10000 {
			errs = append(errs, "minimumPaymentPercent: decimal between 0 and 100")
		}
		out["minimumPaymentPercent"] = p
	}
	if fields == 0 {
		errs = append(errs, "at least one of lastFour, cardLimit, minimumPaymentPercent is required")
	}
	if errs != nil {
		return nil, errs
	}
	return out, nil
}

func normalizeEmpty(raw json.RawMessage, _ vctx) (any, []string) {
	var in map[string]any
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	return map[string]any{}, nil
}

func normalizeEnumFields(fields map[string][]string) func(json.RawMessage, vctx) (any, []string) {
	return func(raw json.RawMessage, _ vctx) (any, []string) {
		var in map[string]any
		if errs := decode(raw, &in); errs != nil {
			return nil, errs
		}
		out := map[string]any{}
		var errs []string
		for key, allowed := range fields {
			v, present := in[key]
			if !present || v == nil || v == "" {
				continue
			}
			s, ok := v.(string)
			if !ok || !inSet(s, allowed) {
				errs = append(errs, key+": one of "+strings.Join(allowed, ", "))
				continue
			}
			out[key] = s
		}
		return out, errs
	}
}

func normalizeOptionalName(field string) func(json.RawMessage, vctx) (any, []string) {
	return func(raw json.RawMessage, _ vctx) (any, []string) {
		var in map[string]any
		if errs := decode(raw, &in); errs != nil {
			return nil, errs
		}
		out := map[string]any{}
		if s, ok := in[field].(string); ok {
			if name := cleanName(s); name != "" {
				out[field] = name
			}
		}
		return out, nil
	}
}

func normalizeChips(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		Chips []string `json:"chips"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var chips []string
	for _, ch := range in.Chips {
		// Önce temizle, sonra biçimle: tutardaki bölünmez boşluk korunur.
		ch = textfmt.RenderPlain(cleanName(ch), c.Locale)
		if ch == "" {
			continue
		}
		if r := []rune(ch); len(r) > 40 {
			ch = strings.TrimSpace(string(r[:40]))
		}
		chips = append(chips, ch)
	}
	if len(chips) == 0 || len(chips) > 4 {
		return nil, []string{"chips: 1 to 4 short texts"}
	}
	return map[string]any{"chips": chips}, nil
}

func normalizeScreen(raw json.RawMessage, _ vctx) (any, []string) {
	var in struct {
		Screen string `json:"screen"`
		Name   string `json:"name"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	if !inSet(in.Screen, screens) {
		return nil, []string{"screen: one of " + strings.Join(screens, ", ")}
	}
	out := map[string]any{"screen": in.Screen}
	if in.Screen == "debt_detail" || in.Screen == "account_detail" {
		name := cleanName(in.Name)
		if name == "" {
			return nil, []string{"name: required for " + in.Screen}
		}
		out["name"] = name
	}
	return out, nil
}

func normalizeQuery(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		From         string        `json:"from"`
		To           string        `json:"to"`
		Kind         string        `json:"kind"`
		CategoryKeys []string      `json:"categoryKeys"`
		Text         string        `json:"text"`
		MinAmount    decimalString `json:"minAmount"`
		MaxAmount    decimalString `json:"maxAmount"`
		GroupBy      string        `json:"groupBy"`
		Limit        int           `json:"limit"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	out := map[string]any{"currency": c.Currency}
	for key, v := range map[string]string{"from": in.From, "to": in.To} {
		if v == "" {
			continue
		}
		if !validDate(v) {
			errs = append(errs, key+": YYYY-MM-DD")
		}
		out[key] = v
	}
	if in.Kind != "" {
		if !inSet(in.Kind, []string{"expense", "income", "transfer"}) {
			errs = append(errs, "kind: expense, income or transfer")
		}
		out["kind"] = in.Kind
	}
	if len(in.CategoryKeys) > 0 {
		for _, k := range in.CategoryKeys {
			if !inSet(k, CategoryKeys) {
				errs = append(errs, "categoryKeys: unknown category "+k)
			}
		}
		out["categoryKeys"] = in.CategoryKeys
	}
	if t := cleanName(in.Text); t != "" {
		out["text"] = t
	}
	if in.MinAmount != "" {
		out["minAmount"] = positiveAmount("minAmount", in.MinAmount, c.Currency, &errs)
	}
	if in.MaxAmount != "" {
		out["maxAmount"] = positiveAmount("maxAmount", in.MaxAmount, c.Currency, &errs)
	}
	groupBy := in.GroupBy
	if groupBy == "" {
		groupBy = "none"
	}
	if !inSet(groupBy, []string{"none", "category", "merchant", "day", "week", "month"}) {
		errs = append(errs, "groupBy: none, category, merchant, day, week or month")
	}
	out["groupBy"] = groupBy
	limit := in.Limit
	if limit == 0 {
		limit = 20
	}
	if limit < 1 || limit > 50 {
		errs = append(errs, "limit: 1 to 50")
	}
	out["limit"] = limit
	if errs != nil {
		return nil, errs
	}
	return out, nil
}

func normalizeSimulation(raw json.RawMessage, c vctx) (any, []string) {
	var in struct {
		ExtraMonthly decimalString `json:"extraMonthly"`
		Strategy     string        `json:"strategy"`
	}
	if errs := decode(raw, &in); errs != nil {
		return nil, errs
	}
	var errs []string
	out := map[string]any{"currency": c.Currency}
	out["extraMonthly"] = positiveAmount("extraMonthly", in.ExtraMonthly, c.Currency, &errs)
	if in.Strategy != "" {
		if !inSet(in.Strategy, []string{"avalanche", "snowball"}) {
			errs = append(errs, "strategy: avalanche or snowball")
		}
		out["strategy"] = in.Strategy
	}
	if errs != nil {
		return nil, errs
	}
	return out, nil
}
