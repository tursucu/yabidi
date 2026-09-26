# ConfirmCard

Asistanın kaydetmeden önce kullanıcı onayı istediği kart; tekli ve çoklu.

## Kurallar
- Asistan hiçbir kaydı kendiliğinden yapmaz; her kayıt bu kartla onaylanır.
- Eylemler: Onayla (birincil), Düzenle (ikincil), Vazgeç (metin).
- Çoklu seçimde varsayılan seçimler asistanın emin olduklarıdır; emin olmadığı satır seçilmemiş gelir ve nedeni yazar.
- Onaydan sonra kart tek satıra küçülür ve "Kaydedildi" rozeti alır.

## Durumlar
- Okunuyor (iskelet + spinner), okunamadı (neden + ne yapmalı), onaylandı.
