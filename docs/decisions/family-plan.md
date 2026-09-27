# Planlar ve aile planı

**Durum: v2'ye ertelendi (kurucu, 26 Eylül 2026).** v1'de iki plan olacak: Ücretsiz ve Bireysel. Aşağıdaki tasarım v2 için saklanıyor.

**Karar (kurucu, 26 Eylül 2026):**
- Üç plan olacak: Ücretsiz, Bireysel, Aile.
- Aile planı 2 kişiliktir; örneğin eşler evi birlikte yönetir.
- Ekranlar mevcut tasarım sistemi bileşenleriyle yapılır.

## Planlar (öneri, fiyat kurucunun kararı)
| | Ücretsiz | Bireysel | Aile (2 kişi) |
|---|---|---|---|
| Hesap, hareket, bütçe, hedef, borç planı | ✓ | ✓ | ✓ |
| Sohbet | ayda 10 mesaj | sınırsız | sınırsız, iki kişiye |
| Fiş ve ekstre okuma | — | ✓ | ✓ |
| Eşle paylaşım | — | — | ✓ |
| Fiyat | 0 | 99,99 ₺/ay · 799,99 ₺/yıl (bugünkü) | öneri: bireyselin yaklaşık 1,5 katı |

## Aile nasıl çalışır
- **Cüzdanlar ayrıdır.** Her üyenin hesapları sunucuda kendisine aittir; örneğin Ali'nin maaş hesabı, Ayşe'nin maaş hesabı.
- **Varsayılan olarak eşin görür.** Her üye diğerinin hesaplarını ve hareketlerini, kimin eklediğiyle birlikte görür.
- **Gizli seçeneği:** hesap ya da hareket eklerken "Gizli" seçilirse eşin onu hiç görmez. Gizli hesabın hareketleri de gizlidir. Gizlilik sonradan açılıp kapatılabilir; bunu yalnızca sahibi yapar.
- **Ortak hesap:** isteğe bağlı; örneğin ev kartı ya da ev nakdi. İki üye de hareket ekleyebilir. Bakiyeyi sunucu hesaplar, çünkü iki kişi aynı anda ekleyebilir.
- **Yetki:** bir kaydı yalnızca ekleyen değiştirip silebilir; hareket, hesap bilgisi, bütçe ve hedef için geçerli.
  - Eşin kayıtlarını görürsün ama değiştiremezsin; ekranda "Bu hareketi Ayşe ekledi" yazar.
  - Kural sunucuda da uygulanır.
- **Görünüm:** ortak ya da eşe açık hareket satırında ekleyenin baş harfi durur, detayda "Ekleyen: Mehmet" yazar.
- **Bildirim:** ortak hesabın son ödeme hatırlatması iki üyeye de gider. İsteğe bağlı: "Ayşe Market'e 640 ₺ harcadı".

## Davet
1. **Aboneliği alan davet eder.** Aile aboneliğini alan yönetici olur ve eşinin e-postasını yazar.
2. **E-posta gider.** İçinde bir bağlantı ve 6 haneli davet kodu vardır; davet 7 gün geçerlidir. Web sitesi olmadığı için ilk sürümde kod yedeği şarttır. Site gelince bağlantı uygulamayı doğrudan açar.
3. **Eş katılır.** Uygulamayı indirir, kayıt olur ve telefonunu doğrular; ikisi de zorunlu. Sonra bağlantıya dokunur ya da kodu girer ve aileye katılır.
4. **Ayrılma:** yönetici eşi çıkarabilir, eş ayrılabilir.
   - Ayrılınca iki taraf da kendi cüzdanını tutar.
   - Ortak hesap yöneticide kalır. Ayrılanın eklediği hareketler ortak hesapta kalır ve kimin eklediği görünür.

## Abonelik
- **Satın alma:** v1'deki altyapıyla, StoreKit 2 ve kendi sunucumuz; RevenueCat yok (pricing-and-subscriptions.md).
  - Aile aboneliği aynı "yabidi Premium" grubunda ayrı bir ürün olur.
  - Sunucu işlemi ve App Store Server Notifications'ı doğrulayıp hakkı yöneticiye yazar (`api/internal/billing`).
  - Eşin Premium'u yöneticinin hakkından türer.
  - Google Play gelince onun faturalandırması sunucuya ayrıca eklenir.
- **Aile hakkı:** yöneticinin aile aboneliği iki üyeye de Premium verir.
- **Abonelik biterse:** paylaşım ve ortak hesap salt okunur olur; veri silinmez.
- **Apple'ın "Aile Paylaşımı"ndan farkı:** o ayrı bir özellik. Bizimki e-postayla davettir, Android'le de çalışır.

## Açık sorular
- **Fiyatlar:** App Store Connect'te tanımlanacak.
- **Ev bütçesi:** ortak bir "ev bütçesi" olsun mu? Olursa hangi harcamalar sayılır: ortak hesaptakiler mi, eşe açık tüm giderler mi? Gizli giderler toplama girer mi?
- **Hareket gizleme:** eşe açık bir hesaptaki tek bir hareket gizlenirse eşi bakiyeyi görür ama o hareketi görmez. Kabul mü, yoksa hareket gizleme yalnızca gizli hesaplarda mı olsun?
