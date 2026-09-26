// API'nin MongoDB hesabı: yalnızca "yabidi" veritabanında readWrite + dbAdmin
// (koleksiyon doğrulayıcıları collMod ister). Yönetici (root) hesabı API'ye verilmez.
//
// Boş birimle ilk açılışta Mongo imajı bu dosyayı kendisi çalıştırır. deploy.sh
// her kurulumda yeniden çalıştırır: hesap yoksa açar, varsa parolasını ve
// rollerini günceller (MONGO_APP_PASSWORD değişince yeni parola geçer).
const user = process.env.MONGO_APP_USER;
const pwd = process.env.MONGO_APP_PASSWORD;
if (!user || !pwd) {
  throw new Error('MONGO_APP_USER ve MONGO_APP_PASSWORD gerekli');
}
const app = db.getSiblingDB('yabidi');
const roles = [
  { role: 'readWrite', db: 'yabidi' },
  { role: 'dbAdmin', db: 'yabidi' },
];
if (app.getUser(user)) {
  app.updateUser(user, { pwd, roles });
  print(`mongo: ${user} hesabı güncellendi`);
} else {
  app.createUser({ user, pwd, roles });
  print(`mongo: ${user} hesabı açıldı`);
}
