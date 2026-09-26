# DebtCard

Tek borcun özeti: kalan, ödenen oran, kapanış, sıradaki ödeme.

## Kurallar
- Kalan tutar `amount-md` ve `text-primary`; borç büyüklüğü kırmızıyla gösterilmez.
- Ödenen oran `positive` çubuk; kapanış tarihi planın tahminidir.
- Geciken ödeme `negative` rozet + somut eylem ("Ödeme kaydet", "Ödedim, eşleştir").
- Kapanan borç `positive` rozet; kutlama yalnızca kapandığı an.
