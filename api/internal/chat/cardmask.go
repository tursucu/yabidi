package chat

import "strings"

// Kart numarası güvenlik ağı. Ekin metnini telefon maskeler (iOS DocumentMasker,
// spec/document-masking.json); sunucu kart numarasını bir kez daha arar: eski
// ya da hatalı bir istemcinin atladığı numara modele ve sohbet kaydına gitmez.
// Kural telefonunkiyle aynıdır:
//   - Tek boşluk ya da tireyle ayrılmış rakam grupları bir dizidir. Önünde
//     rakam, ".", "," ya da "/" olan (tarihin, tutarın parçası) dizi başlamaz;
//     ardından rakam ya da ".5", ",00", "/28" gelen son grup diziye girmez.
//   - Dizide kart biçimli bölümler: tek grup 13–19 rakam; 4-4-4-(1…4) ve
//     4-4-4-4-(1…3); Amex 4-6-5; Diners 4-6-4. Luhn'dan geçenler, üst üste
//     binenler birleşerek "•••• " + son dört rakam olur.
// Maskelenmiş metinde ("•••• 1234") bir şey değiştirmez.

// maskCardNumbers kart numaralarını maskeler; kaç numara maskelendiğini döndürür.
func maskCardNumbers(s string) (string, int) {
	var out strings.Builder
	count := 0
	i := 0
	for i < len(s) {
		if !isASCIIDigit(s[i]) || (i > 0 && isRunBlocker(s[i-1])) {
			out.WriteByte(s[i])
			i++
			continue
		}
		groups := digitGroups(s, i)
		if len(groups) == 0 {
			// Başlayamayan dizi (ör. 19'dan uzun rakam): rakamların hepsi olduğu gibi kalır.
			j := i
			for j < len(s) && isASCIIDigit(s[j]) {
				j++
			}
			out.WriteString(s[i:j])
			i = j
			continue
		}
		end := groups[len(groups)-1][1]
		out.WriteString(maskRun(s, groups, &count))
		i = end
	}
	return out.String(), count
}

// digitGroups start'ta başlayan dizinin grupları ([başlangıç, bitiş)). Grup en
// çok 19 rakamdır; uzun grup ve ardında ".5", ",00", "/28" ya da rakam olan son
// gruplar düşer (telefondaki düzenli ifadenin geri izlemesiyle aynı).
func digitGroups(s string, start int) [][2]int {
	var groups [][2]int
	j := start
	for {
		k := j
		for k < len(s) && isASCIIDigit(s[k]) {
			k++
		}
		groups = append(groups, [2]int{j, k})
		if k+1 < len(s) && (s[k] == ' ' || s[k] == '-') && isASCIIDigit(s[k+1]) {
			j = k + 1
			continue
		}
		break
	}
	// Uzun gruptan itibaren kes; sondan, ardı rakamla devam eden grupları at.
	for n, g := range groups {
		if g[1]-g[0] > 19 {
			groups = groups[:n]
			break
		}
	}
	for len(groups) > 0 {
		end := groups[len(groups)-1][1]
		if end < len(s) && isASCIIDigit(s[end]) {
			groups = groups[:len(groups)-1]
			continue
		}
		if end+1 < len(s) && (s[end] == '.' || s[end] == ',' || s[end] == '/') && isASCIIDigit(s[end+1]) {
			groups = groups[:len(groups)-1]
			continue
		}
		break
	}
	return groups
}

// maskRun dizinin kart biçimli ve Luhn'dan geçen bölümlerini maskeler.
func maskRun(s string, groups [][2]int, count *int) string {
	type span struct{ from, to int }
	var spans []span
	for a := range groups {
		for b := a; b < len(groups); b++ {
			if !cardShape(groups[a : b+1]) {
				continue
			}
			var digits []byte
			for _, g := range groups[a : b+1] {
				digits = append(digits, s[g[0]:g[1]]...)
			}
			if luhnValid(digits) {
				spans = append(spans, span{a, b})
			}
		}
	}
	// Üst üste binenler birleşir (spans başlangıca göre sıralıdır).
	var merged []span
	for _, sp := range spans {
		if n := len(merged); n > 0 && sp.from <= merged[n-1].to {
			merged[n-1].to = max(merged[n-1].to, sp.to)
			continue
		}
		merged = append(merged, sp)
	}
	var b strings.Builder
	pos := groups[0][0]
	for _, sp := range merged {
		b.WriteString(s[pos:groups[sp.from][0]])
		var digits []byte
		for _, g := range groups[sp.from : sp.to+1] {
			digits = append(digits, s[g[0]:g[1]]...)
		}
		b.WriteString("•••• ")
		b.Write(digits[len(digits)-4:])
		pos = groups[sp.to][1]
		*count++
	}
	b.WriteString(s[pos:groups[len(groups)-1][1]])
	return b.String()
}

// cardShape: tek grup 13–19; 4-4-4-(1…4), 4-4-4-4-(1…3); 4-6-5; 4-6-4.
func cardShape(groups [][2]int) bool {
	lengths := make([]int, len(groups))
	total := 0
	for i, g := range groups {
		lengths[i] = g[1] - g[0]
		total += lengths[i]
	}
	if total < 13 || total > 19 {
		return false
	}
	if len(lengths) == 1 {
		return true
	}
	allFour := true
	for _, l := range lengths[:len(lengths)-1] {
		if l != 4 {
			allFour = false
			break
		}
	}
	if last := lengths[len(lengths)-1]; allFour && last >= 1 && last <= 4 {
		return true
	}
	return len(lengths) == 3 && lengths[0] == 4 && lengths[1] == 6 && (lengths[2] == 5 || lengths[2] == 4)
}

// luhnValid Luhn sağlaması.
func luhnValid(digits []byte) bool {
	sum := 0
	for i := len(digits) - 1; i >= 0; i-- {
		v := int(digits[i] - '0')
		if (len(digits)-1-i)%2 == 1 {
			v *= 2
			if v > 9 {
				v -= 9
			}
		}
		sum += v
	}
	return len(digits) > 0 && sum%10 == 0
}

func isASCIIDigit(c byte) bool { return c >= '0' && c <= '9' }

// isRunBlocker önündeyken rakam dizisi başlamayan karakterler (tarih ve tutar).
func isRunBlocker(c byte) bool { return isASCIIDigit(c) || c == '.' || c == ',' || c == '/' }
