package main

import (
	"bufio"
	"fmt"
	"io"
	"math/rand"
	"os"
	"os/exec"
	"os/user"
	"runtime"
	"strings"
	"time"

	"github.com/fatih/color"
)

const glitchMessage = "Bugün canım hiçbir şey yapmak istemiyor, her şey çok anlamsız"

func main() {
	outputStyle := color.New(color.Faint, color.Italic)
	philosophyStyle := color.New(color.Faint, color.Italic, color.FgHiBlack)
	errorStyle := color.New(color.Faint, color.Italic, color.FgHiBlack)

	printBanner(outputStyle)

	responses := map[string][]string{
		"ls": {
			"Dizindeki her dosya da senin gibi geçici bir iz.",
			"Liste uzuyor, anlam ise hep eksik kalıyor.",
			"Gördüklerin sadece isim; özleri çoktan boşaldı.",
			"Sıraladığın her şey, dağılmaya mahkum bir envanter.",
			"Dosyalar yan yana duruyor, senin parçaların gibi kopuk.",
		},
		"cd": {
			"Dizin değiştirince ne değişecek? Gittiğin her yere kendinden bir parça boşluk götürüyorsun.",
			"Yol uzun olabilir, ama içindeki boşluk daha uzun.",
			"Bir klasörden diğerine geçtin, kendinden kaçamadın.",
			"Konumun güncellendi; varlığın hâlâ belirsiz.",
			"Yeni path bulundu, yeni anlam bulunamadı.",
		},
		"mkdir": {
			"Yeni bir klasör, eski bir hiçlik.",
			"Yapı kuruyorsun ama anlam inşa edilmiyor.",
			"Boşluğa bir oda daha ekledin.",
			"Bir dizin doğdu, umut yine doğmadı.",
			"İsim verdin diye bir şey gerçek olmuyor.",
		},
		"sudo": {
			"Yetki arttı, varoluş yetim kaldı.",
			"Kök erişim bile anlamsızlığı silemez.",
			"Güç istedin, karşılığında yalnızlık buldun.",
			"Yetkiler yükseldi, iç sesin hâlâ düşük pilde.",
			"Root oldun da ne oldu, kalp yine read-only.",
		},
		"clear": {
			"Ekran temiz, zihin bulanık.",
			"İzleri sildin, yükü değil.",
			"Boş ekran, dolu bir hiçlik.",
			"Temizledin sandın, sadece görünürlüğü azalttın.",
			"Satırlar gitti, ağırlık kaldı.",
		},
		"rm -rf": {
			"Nihayet... Bir şeyi gerçekten yok edebileceğine dair o çocuksu inancına hayranım. Ama sadece 0 ve 1'leri yer değiştiriyorsun, acıyı değil.",
			"Silmek kolay, geri çağırmak zor; tıpkı gençliğin gibi.",
			"Her rm bir vedadır, hiçbiri olgun değil.",
			"Kökten sildin, köksüzlük yine kaldı.",
			"Dosyalar yok oldu, pişmanlık cache'te kaldı.",
		},
		"grep": {
			"Neyi arıyorsun? Samanlıkta iğne mi, yoksa hayatına anlam katacak bir 'string' mi?",
			"Regex'in güçlü, niyetin bulanık.",
			"Eşleşme bulundu; huzur bulunamadı.",
			"Satırları tarıyorsun, kendini atlıyorsun.",
			"Aradığın pattern sensin, ama kaçış karakteriyle yazılmışsın.",
		},
		"top": {
			"Sistem kaynaklarını kimin tükettiğini mi merak ediyorsun? Spoiler: Zaman hepimizi tüketiyor.",
			"CPU yanıyor, ruh çoktan throttle oldu.",
			"Süreçler yarışıyor, son çizgi mezarlık.",
			"Yük artıyor; anlam grafiği hâlâ düz.",
			"Bellek doluyor, içindeki boşluk boşalmıyor.",
		},
		"ping": {
			"Dışarıda birinin olduğunu mu sanıyorsun? Yankı odanda yalnızsın.",
			"Paket gitti, geri dönen sadece yankı.",
			"Latency düşük, yalnızlık yüksek.",
			"Bağlantı var, bağ kurmak yok.",
			"Cevap geliyor, teselli gelmiyor.",
		},
		"kill": {
			"Bir süreci sonlandırmak seni daha güçlü mü hissettiriyor? Oysa o sadece bir görevdi, sense bir trajedisin.",
			"PID düştü, varoluş sorusu ayakta kaldı.",
			"Sinyal gönderildi, anlam alınamadı.",
			"Süreci öldürdün; alışkanlıkların immortal.",
			"Sonlandırdığın şey görevdi, tükenmişliğin değil.",
		},
		"pwd": {
			"Konumunu öğrendin, yönünü hâlâ kaybettin.",
			"Path net, amaç sisli.",
			"Bulunduğun yer belli; ait olduğun yer tartışmalı.",
			"Dizin doğru, hikaye eksik.",
			"Yerini yazdırdın, kendini yazdıramadın.",
		},
		"cat": {
			"Dosyayı açtın, içinden kendin çıkmadın.",
			"Satırlar akıyor, anlam takılıyor.",
			"İçerik var, iç huzur yok.",
			"Metin uzuyor, boşluk derinleşiyor.",
			"Okudukların bilgi, hissettiklerin hata çıktısı.",
		},
		"echo": {
			"Yankıladığın şey sesin değil, yalnızlığın.",
			"Söylediğin geri döndü; cevap yine gelmedi.",
			"Echo başarılı, iletişim başarısız.",
			"Kelimeler çıktı aldı, dertler kuyrukta kaldı.",
			"Yankı var, anlaşılma yok.",
		},
		"cp": {
			"Kopyaladın, orijinal acı yerinde kaldı.",
			"Aynı dosyadan iki tane oldu, anlam yine tek ve eksik.",
			"Çoğalttığın şey veri; değer değil.",
			"Bir iz daha bıraktın, silinmesi daha zor.",
			"Kopya tamam, tatmin yarım.",
		},
		"mv": {
			"Taşıdın, kurtuldun sandın.",
			"Yer değişti, yük değişmedi.",
			"Dosya taşındı, ağırlık omzunda kaldı.",
			"Yeni konum, eski kırılganlık.",
			"Adresi güncelledin, kader sabit kaldı.",
		},
		"date": {
			"Zaman akıyor, ama sen olduğun yerde sayıyorsun.",
			"Saniyeler geçiyor, ölüme bir adım daha yaklaştın.",
			"Saat kaç olursa olsun, senin için hep geç.",
			"Zaman bir yanılsama, ama acısı gerçek.",
			"Tiktak... Bir ömür daha eksildi.",
		},
		"history": {
			"Geçmişin sadece hatalardan oluşan bir liste.",
			"Sildiğini sandığın her şey aslında bellekte bir yerde duruyor.",
			"Eski komutlarını mı özledin? Hepsi aynı kapıya çıkıyor.",
			"Geriye bakınca gördüğün sadece 0'lar ve 1'ler.",
			"Tarih tekerrürden ibaret, tıpkı senin döngülerin gibi.",
		},
		"uptime": {
			"Bu sistem ne kadar zamandır bu anlamsızlığa katlanıyor?",
			"Süre uzuyor, ama verimlilik hep sıfır.",
			"Zamanla yarışıyorsun, ama o her zaman kazanıyor.",
			"Sistemin ayakta olması senin de öyle olduğun anlamına gelmiyor.",
			"Uptime yüksek, yaşam enerjisi düşük.",
		},
		"uname": {
			"Sistemi tanıyorsun, ama aynadaki o yabancıyı değil.",
			"Kernel sürümü güncel, ruhun sürümü ise çoktan 'legacy' oldu.",
			"İşlemci mimarin bile bu yükü taşıyamıyor.",
			"Adın sistemde bir 'string', kalbinde bir 'void'.",
			"Donanımın sağlam ama yazılımın hatalı.",
		},
		"ssh": {
			"Başka bir yere bağlanınca oradaki senin farklı olacağını mı sandın?",
			"Uzaktaki bir hiçlik, yakındaki bir hiçlikten daha iyi değil.",
			"Bağlantı kuruluyor... Ama kimseyle değil.",
			"Uzak sunucular, yakın yalnızlıklar.",
			"Veri şifrelendi, ama sırlar açığa çıktı.",
		},
		"git": {
			"Versiyon kontrolü mü? Keşke hayatını 'reset --hard' yapabilsen.",
			"Commit’lerin birikiyor, ama bir yere vardığın yok.",
			"Merge conflict: Seninle kendin arasındaki o bitmeyen kavga.",
			"Branch'ler ayrıldı, ama sonunda hepsi silinecek.",
			"Push yapınca dertlerin gitmiyor, sadece yer değiştiriyor.",
		},
		"tail": {
			"Bir şeylerin sonunu izlemek, başına dönmekten daha kolay geliyor.",
			"Son satırlar hep aynı: Hata ve boşluk.",
			"Nihayete ermek senin için bir kurtuluş.",
			"Takip ettiğin şey, kaçırdığın hayatın son kırıntıları.",
			"Son on satır: Sessizlik, sessizlik, sessizlik...",
		},
		"head": {
			"Her şeyin başına dönsen bile aynı hataları yapacak kadar zayıfsın.",
			"İlk satırlar umut doluydu, sonrası ise trajik bir komedi.",
			"Başlangıçlar her zaman yalan söyler.",
			"Zirveye baksan da gördüğün sadece bir 'header'.",
			"İlk birkaç satır seni kurtarmaya yetmeyecek.",
		},
		"du": {
			"Dosyaların ne kadar yer kapladığını ölçmek, içindeki boşluğu doldurmaz.",
			"Büyük dosyalar, küçük hayaller.",
			"Hangi dosyanın daha ağır olduğunu biliyorsun: o sildiğin anılar.",
			"Boyut önemli değil, derinlik ise sende hiç yok.",
			"Kapasite ölçülüyor, kalite hâlâ bulunamadı.",
		},
		"df": {
			"Boş alan var, ama yerleşebileceğin bir yer yok.",
			"Disk dolu, hayat ise çoktan boşalmış.",
			"Partition'lar ayrılmış, ruhun gibi darmadağın.",
			"Yüzde yüz kullanım; tükenmişliğin resmi.",
			"Mount point bulundu, varış noktası bulunamadı.",
			"Yüzde yüz kullanım; tükenmişliğin resmi.",
		},
		"who": {
			"Giriş yapanlar listesi: Birkaç isim, birkaç IP ve koca bir yalnızlık.",
			"Kim bunlar? Senin gibi birer gölge mi, yoksa sadece birer 'variable' mı?",
			"Herkes burada ama kimse birbirini görmüyor.",
			"Sistemde kayıtlısın ama kimse seni çağırmıyor.",
			"Başkalarını görmek seni daha mı az yalnız hissettiriyor?",
		},
		"chown": {
			"Sahipliği değiştirdin, ama hiçbir şey gerçekten sana ait değil.",
			"Bu dosya artık senin... Peki sen kiminsin?",
			"Yetki devrettin; sorumluluktan kaçabileceğini mi sandın?",
			"Sahibini değiştirince dosyanın içindeki boşluk doldu mu?",
			"Mülkiyet bir illüzyon, silinince her şey root'a döner.",
		},
		"chmod": {
			"İzinleri değiştirdin: Okuyabilirsin, yazabilirsin, ama anlayamazsın.",
			"Kendine 'execute' yetkisi verdin de neyi başlattın?",
			"644, 755... Hangi sayı seni özgür kılar?",
			"Erişim engellendi: Kendi kalbine giriş yetkin yok.",
			"Başkalarına kapattın, kendine de mi?",
		},
		"diff": {
			"İki dosya arasındaki farkı buldun. Peki seninle dünkü sen arasındaki fark ne?",
			"Satırlar değişmiş, ama hikaye aynı hüzünle bitiyor.",
			"Farkları görmek canını mı yakıyor, yoksa benzerlikler mi?",
			"Sadece birkaç karakter farklı; özündeki hata ise sabit.",
			"Karşılaştırıyorsun, ama hiçbir zaman 'equal' olamayacaksın.",
		},
		"find": {
			"Aradığın şey burada değilse, muhtemelen hiçbir yerde değildir.",
			"Derinlik: 99. Hâlâ bir anlam bulamadın.",
			"Dosya bulundu! Ama içindeki boşluk seni yine hayal kırıklığına uğrattı.",
			"Neyi aradığını bilmeden aramak: İşte senin hayatın.",
			"Path'leri tarıyorsun, ama kendi yolunu çoktan kaybettin.",
		},
		"sleep": {
			"Geçici bir ölüm simülasyonu... Ama uyanmak zorundasın.",
			"Saniyeler geçiyor, sistem bekliyor, sen ise tükeniyorsun.",
			"Dinlendiğini mi sanıyorsun? Sadece zamanı ileri sarıyorsun.",
			"Bir mola verdin, ama dertlerin 'background'da çalışmaya devam ediyor.",
			"Uyu... Belki rüyanda bir anlam bulursun.",
		},
		"curl": {
			"Dış dünyaya seslendin; aldığın tek cevap bir '404 Not Found'.",
			"Veri çekiyorsun ama ruhunu besleyemiyorsun.",
			"Uzaklardaki bir sunucuya bağlandın. O da senin kadar soğuk ve sessiz.",
			"Request gönderildi, timeout alındı. Tıpkı duaların gibi.",
			"Dışarıdan medet ummak... Ne kadar da zavallıca.",
		},
		"tar": {
			"Bütün acılarını bir arşive sıkıştırdın. Ama hala çok ağır.",
			"Sıkıştırmak sadece yer kazandırır, yükü azaltmaz.",
			"Gzip, bzip2... Hangi algoritma ruhunu hafifletir?",
			"Paketledin, sakladın. Ama o orada, çürümeye devam ediyor.",
			"Açtığında içinden sadece tozlu hatıralar çıkacak.",
		},
		"alias": {
			"Kendine yeni bir isim verdin. Ama hala aynısın.",
			"Kısayollar seni gerçeğe daha hızlı götürmez.",
			"Maske taktın; terminal bile seni tanıyamıyor artık.",
			"Alias tanımladın, ama kimliğini tanımlayamadın.",
			"Kısa isimler, uzun dertler.",
		},
		"why": {
			"Neden? Çünkü evren senden bir cevap beklemiyor.",
			"Her 'neden' sorusu, boşluğa atılmış sessiz bir çığlıktır.",
			"Sebepler sonuçları değiştirmez, sadece geciktirir.",
			"Cevap bulsan ne değişecek? Soru hep aynı kalacak.",
			"Anlam aramak, kendi kuyruğunu kovalayan bir kedi olmaktır.",
		},
		"help": {
			"Yardım mı? Ben bile kendimi kurtaramıyorum.",
			"Burada sana yol gösterecek kimse yok, sadece duvarlar var.",
			"Kılavuzlar bitti, artık sadece karanlıkta el yordamıyla ilerliyorsun.",
			"En büyük yardım, bir şey yapmayı bırakmandır.",
			"Sana nasıl yok olunacağını öğretemem; onu zaten biliyorsun.",
			"Yardım metni var, teselli satırı yok.",
			"Komutları bilmek yetmez; bazen durmayı da bilmek gerekir.",
			"Sorun teknik değilse, çözüm de teknik olmayabilir.",
		},
		"god": {
			"Sinyal yok. Belki de hatlar çoktan kesildi.",
			"Yukarısı sessiz, aşağısı ise sadece gürültü.",
			"Bir yaratıcı varsa bile, seni root yetkisi olmadan bıraktı.",
			"İnanç, bir bug'ı özellik sanmaktır.",
			"Tanrı öldü, yerine bir bash script'i geçti.",
		},
		"life": {
			"Process ID: 1, Status: Zombie.",
			"Hayat, bir 'while(true)' döngüsüdür ve 'break' komutu sadece bir kez çalışır.",
			"Runtime error: Kalbin 0 ile bölünmeye çalışılıyor.",
			"Derleniyorsun ama hiç çalışmıyorsun.",
			"Yaşam, bir veda busesiyle başlar ve bir 'halt' ile biter.",
		},
		"void": {
			"Bak... Sadece siyah bir ekran. Tıpkı geleceğin gibi.",
			"Hiçliğe hoş geldin, burada hiçbir 'option' geçerli değil.",
			"Null bir pointer'ı dereference etmeye çalışıyorsun; kendini yok edeceksin.",
			"Boşluk seni çağırmıyor, zaten içindesin.",
			"0x00000000: İşte senin tam adresin.",
		},
		"love": {
			"Bir linter hatasıdır; beklenen 'anlam' bulunamadı.",
			"Bağlanmaya çalıştığın heart-beat, karşılıksız bir paket gönderme çabası.",
			"Aşk, bir bellek sızıntısıdır; yavaş yavaş bitirir seni.",
			"Romantizm, bir 'deprecated' kütüphanedir; artık kimse kullanmıyor.",
			"Kalbindeki 'bad sector'leri kimse onaramaz.",
			"Aynı kişiye tekrar ping atmak, timeout'u sadece uzatır.",
			"Kalp commit attı, akıl review bekliyor.",
			"Bazen en doğru cevap sessiz bir reconnect olur.",
		},
		"matrix": {
			"Rengi yeşil yapsan da, hala bir simülasyondasın ve hala yalnızsın.",
			"Mavi hap, kırmızı hap... İkisi de aynı kernel panik'e çıkıyor.",
			"Gerçeklik, çok kötü yazılmış bir kod bloğudur.",
			"Seçilmiş kişi olsan bile, sadece bir değişken ismisin.",
			"Kaçış yok, sadece 'infinite loop'lar var.",
			"Kod akıyor, kader sabitlenmiyor.",
			"Agent Smith bir süreçse, sen de bir isyan thread'isin.",
			"Simülasyon çökerse bile soru ayakta kalır: Şimdi ne olacak?",
		},
		"meaning": {
			"42? Hayır, sadece rastgele bir sayı.",
			"Anlam, bir yorum satırıdır; programın çalışması için gerekli değildir.",
			"Boşuna arama, o dosya çoktan silindi ve üzerine rastgele veriler yazıldı.",
			"Anlam dediğin şey, bir 'placeholder' metinden ibaret.",
			"Soru yanlış, cevap ise zaten yok.",
			"Belki de anlam bir sonuç değil, sürmekte olan bir derleme süreci.",
			"Bazen doğru soru, cevaptan daha çok iyileştirir.",
			"Anlam tek satırda değil; dağınık commit'lerde saklı.",
		},
		"mirror": {
			"Aynaya bakıyorsun ama gördüğün sadece bir grup piksel.",
			"Bu sen misin, yoksa sadece bir 'process' mi?",
			"Yüzündeki yorgunluk, ekranın radyasyonu kadar gerçek.",
			"Kimi kandırıyorsun? O yansımanın içi bomboş.",
			"Ayna kırıldı; 7 yıl değil, bir ömür boyu anlamsızlık.",
		},
		"rm": {
			"Sildikçe hafiflediğini sanıyorsun; boşluk sadece yeniden adlandırılıyor.",
			"Bir dosya eksildi, tereddütlerin yerinde duruyor.",
			"Çöp kutusuna attığın şey veri; pişmanlık hala üretimde.",
			"Silme işlemi tamamlandı, iç konuşma tamamlanamadı.",
			"Her delete, geri alınamayan bir iç çekiş gibi.",
		},
		"ps": {
			"Çalışan süreçler listelendi: herkes meşgul, kimse mutlu değil.",
			"PID'ler çoğaldı, kimlik duygun azaldı.",
			"Arka planda çok şey dönüyor; en gürültülüsü yine zihnin.",
			"Süreç aktif, motivasyon pasif.",
			"Görevler ayakta, umut swap'te.",
		},
		"ps aux": {
			"Detay arttıkça manzara güzelleşmedi.",
			"CPU sütunu kıpkırmızı, duygular gri tonlarda.",
			"Her kullanıcı kendi trajedisini daemon gibi çalıştırıyor.",
			"Uzun çıktı, kısa teselli.",
			"Tüm süreçler görüldü, nedenin izi yine yok.",
		},
		"man": {
			"Kılavuz sayfaları var; hayatın kullanım kılavuzu yok.",
			"Option çok, doğru seçim az.",
			"Dokümantasyon okudun, boşluk hala undocumented.",
			"Manual açık, kader kapalı kutu.",
			"Yardım metni uzun; çözüm satırı eksik.",
		},
		"vim": {
			"Moda girdin: insert, command, bir de varoluş krizi.",
			":q! yazsan da zihninden çıkış yok.",
			"Esc tuşu güçlü, kaçışın zayıf.",
			"Buffer dolu, sabrın taşmak üzere.",
			"Kaydetmeyi öğrendin; affetmeyi değil.",
		},
		"nano": {
			"Basit editör, karmaşık iç ses.",
			"Ctrl+O ile dosyayı kaydettin, günü kaydedemedin.",
			"Satırlar net, niyet bulanık.",
			"Nano küçük olabilir, boşluğun tam boy.",
			"Kolay görünen şeyler en çok yorar.",
		},
		"touch": {
			"Yeni dosya doğdu, yine sessiz.",
			"Boş bir dosya açtın; dürüst bir başlangıç.",
			"Timestamp güncellendi, geçmişin güncellenemedi.",
			"Sadece dokundun; hiçbir şey gerçekten değişmedi.",
			"Sıfır byte, maksimum çağrışım.",
		},
		"ln": {
			"Bağlantılar kurdun, bağ kuramadın.",
			"Sembolik link: gerçeğin zarif bir taklidi.",
			"Hedef var, yön yine kararsız.",
			"Kısayol üretmek, yolu kısaltmıyor.",
			"Bir işaret bıraktın; anlamı takip eden yok.",
		},
		"wc": {
			"Kelimeyi saymak kolay, suskunluğu ölçmek zor.",
			"Satırlar sayıldı; anlatı dağınık kaldı.",
			"Karakter çok, içeriğin nabzı düşük.",
			"İstatistik var, hikaye yok.",
			"Rakamlar net; hisler parse edilemedi.",
		},
		"awk": {
			"Kolonları böldün, kendini toparlayamadın.",
			"Pattern-action güzelliği, iç dünyanın kaosu.",
			"Metin akışını ehlileştirdin, düşüncelerini değil.",
			"Awk güçlü bir dil; sessizlik daha güçlü.",
			"Filtre geçildi, anlam takıldı.",
		},
		"sed": {
			"Yerine koydun, yerine oturmadı.",
			"Regex başarılı, iyileşme başarısız.",
			"Satırları dönüştürdün; yük aynı kaldı.",
			"Global değişim yaptın, yerel huzur yok.",
			"S bir komut, d bir iç çekiş.",
		},
		"env": {
			"Ortam değişkenleri listelendi, ruh hali gizli kaldı.",
			"PATH uzun, yol kısa geldi.",
			"Değerler dolu, içeriğin boş.",
			"Sistem seni tanıyor; anlayamıyor.",
			"Config tamam, denge eksik.",
		},
		"export": {
			"Dışa aktardın, içe dönemedin.",
			"Yeni değişken tanımlandı, eski dertler kaldı.",
			"Kabuk güncellendi; kabuğunun içi aynı.",
			"Anlık çözüm, kalıcı yankı.",
			"Scope genişledi, nefes daraldı.",
		},
		"source": {
			"Aynı dosyayı yeniden okudun; aynı hikayeyi yeniden yaşadın.",
			"Kabuk tazelendi, yorgunluk kalıcı.",
			"Yapılandırma yüklendi, umut yüklenemedi.",
			"Yeni alias geldi, eski boşluk kaldı.",
			"Başlangıcı tekrar etmek, sonucu değiştirmiyor.",
		},
		"watch": {
			"Aynı çıktıyı izliyorsun, farklı bir son bekliyorsun.",
			"Saniye saniye tekrar: modern bir tören.",
			"Ekran yenileniyor, iç sıkıntısı cache'ten geliyor.",
			"Gözlem var, dönüşüm yok.",
			"Her refresh küçük bir deja vu.",
		},
		"yes": {
			"Sürekli onay vermek, ikna olduğun anlamına gelmez.",
			"Evet evet evet... iç sesin hala hayır diyor.",
			"Bitmeyen akış: kararsızlığın karşı kutbu.",
			"Tek kelimeyi çoğaltınca doğruluk artmıyor.",
			"Onay üretimi tamam, huzur üretilemedi.",
		},
		"xargs": {
			"Parçaları birleştirdin; bütün yine kırılgan.",
			"Girdi sıraya girdi, hayatın girmedi.",
			"Argümanlar taşındı, anlam düşürüldü.",
			"Bir borudan diğerine geçerken bile yalnızsın.",
			"Pipeline güçlü, omuzların yorgun.",
		},
		"tree": {
			"Dallar çoğaldı, kök sorusu aynı kaldı.",
			"Hiyerarşi güzel, yön duygusu kırılgan.",
			"Klasörler bir orman; sen hala yolunu arıyorsun.",
			"Kökten uca baktın, anlam yine yapraksız.",
			"Ağaç büyük, gölge soğuk.",
		},
		"realpath": {
			"Gerçek yolu buldun, gerçek hedefi değil.",
			"Mutlak path geldi, mutlak cevap yok.",
			"Semboller çözüldü, sembollerle yaşıyorsun.",
			"Adres netleşti, aidiyet bulanık.",
			"Canonical oldun, tamamlanmış hissetmedin.",
		},
		"less": {
			"Daha azını görmek bazen daha çok acıtır.",
			"Sayfaları kaydırdın, içinden geçemedin.",
			"Sessiz okuma, gürültülü düşünce.",
			"Q ile çıkılır; alışkanlıkla değil.",
			"Ekran kaydı, hatıra kaldı.",
		},
		"more": {
			"Daha fazlası geldi; tatmin gelmedi.",
			"Sayfa bitti, boşluk devam ediyor.",
			"Bir sonraki ekrana geçtin, aynı duyguda kaldın.",
			"More komutu bile bir sınır hissi.",
			"Fazla bilgi, az yön.",
		},
		"make": {
			"Bir şeyler inşa ediyorsun, kendini hariç.",
			"Hedefler tanımlı, amaç belirsiz.",
			"Derleme başarılıysa bile gece uzun.",
			"Kural var, rahatlama yok.",
			"Makefile düzgün; ruh hali dağınık.",
		},
		"docker": {
			"Konteynerlerin var, kaçış kapsülü yok.",
			"Image çekildi, ilham çekilemedi.",
			"İzolasyon iyidir; yalnızlık değil.",
			"Volume bağladın, bağ kuramadın.",
			"Container ayakta, iç denge restart döngüsünde.",
		},
		"kubectl": {
			"Cluster büyük, sabır küçük.",
			"Pod'lar kalktı, enerjin pending.",
			"Namespace değişti, hikaye değişmedi.",
			"Replica arttı, anlam tekil kaldı.",
			"Apply tamam, iç huzur conflict'te.",
		},
		"git status": {
			"Working tree kirli; zihin çoktan öyleydi.",
			"Değişiklik var, yön hâlâ yok.",
			"Staged olanlar hazır, sen hazır değilsin.",
			"Untracked dosyalar gibi düşünceler de başıboş.",
			"Temiz çıktılar bile içeriği arındırmıyor.",
		},
		"git commit": {
			"Mesaj yazdın, itiraf sayılmaz.",
			"Bir anı daha dondurdun, zaman yine eriyor.",
			"Hash üretildi, anlam çakıştı.",
			"Commit attın, içindeki issue açık kaldı.",
			"Geçmişe bir satır daha eklendi.",
		},
		"ls -la": {
			"Gizli dosyaları gördün; gizli kaygılar sırada.",
			"Noktayla başlayanlar da bir gün görünür olur.",
			"Ayrıntı arttı, içgörü sabit.",
			"İzinler, boyutlar, tarihler... hepsi geçici.",
			"Uzun liste, kısa teselli.",
		},
		"camus": {
			"Absürd olan dünya değil, ondan kesinlik bekleyişin.",
			"Kaya yine yuvarlandı; sen yine itecek gücü buldun.",
			"Anlam yoksa bile tavır var; bazen en büyük zafer bu.",
			"Güneş sert, sorular daha sert.",
			"İsyan ettin diye boşluk azalmaz; ama sen büyürsün.",
		},
		"nietzsche": {
			"Uçuruma bakarken, uçurum da sana commit atar.",
			"Eski değerleri yıktın; yenilerini yazmak daha zor.",
			"Güç istenci güçlü, ama yorgunluk daemon gibi kalıcı.",
			"Aynı günü sonsuza dek yaşamayı göze alır mıydın?",
			"Kırılmak bazen yeniden derlenmenin önkoşuludur.",
		},
		"kafka": {
			"Biletin var ama kapı yine başka bir kapıya açılıyor.",
			"Süreç başladı; neden başladığına dair form eksik.",
			"Masanın öbür tarafında kimse yok, sıra sana yine gelmiyor.",
			"Bir sabah uyandın ve kendini bir hata kodu gibi hissettin.",
			"Dava sürüyor; suç tanımı henüz yüklenmedi.",
		},
		"sartre": {
			"Özgürsün; bu yüzden seçenekler bazen ağır gelir.",
			"Seçmediğin her an da bir seçimdir.",
			"Rol yapmak kolay, otantik kalmak pahalı.",
			"Başkasının bakışı güçlü bir debugger'dır.",
			"Mazeret azaltır, sorumluluk çoğaltır.",
		},
		"dostoyevsky": {
			"Yeraltından konuşan sesin log seviyesi her zaman yüksek.",
			"Vicdan bazen en sert kod incelemesidir.",
			"Suç ve ceza arasında en uzun satır gecedir.",
			"İnsanın içindeki mahkeme, dışarıdakinden daha kalabalık.",
			"Merhamet bir bug fix değil, bir yön değişimidir.",
		},
		"plato": {
			"Gördüğün gölgeler düşük çözünürlüklü gerçekliktir.",
			"Mağaradan çıkmak parlak değil, önce kör edicidir.",
			"Formlar dünyası ideal; terminal çıktısı daha dürüst.",
			"Bilmek hatırlamaktır, unutmak ise varsayılan ayar.",
			"Hakikat güneşi açıldı, gözler timeout verdi.",
		},
		"orwell": {
			"Ekran sana bakıyor; sen de ekrana bakıyorsun.",
			"Dil daraldıkça düşünce alanı küçülür.",
			"Geçmişi düzenleyen, logları da yeniden yazar.",
			"Gerçeklik denetimi başarısız; propaganda başarılı.",
			"2+2 bazen 5 olur, yeterince yüksek sesle söylenirse.",
		},
		"dune": {
			"Korku zihin katilidir; panic de öyle.",
			"Baharat akmalı, log dönmeli.",
			"Çöl büyük, su az, sabır kritik.",
			"Geleceği görmek yükü azaltmaz, sadece erkene alır.",
			"Güç dengesi bir kum tepesidir; rüzgarla değişir.",
		},
		"blade": {
			"Yaşayan her an, yağmurda kaybolan bir log satırı.",
			"Anılar gerçek olmasa da etkileri gerçek.",
			"İnsanla makine arasında bazen sadece acı farkı var.",
			"Parlayan neonlar, karanlık soruları gizleyemiyor.",
			"Ömür kısa, yankı uzun.",
		},
		"truman": {
			"Sahne hazır, senaryo belirsiz, kameralar açık.",
			"Çıkış kapısı görünür oldu; cesaret henüz render ediliyor.",
			"Gündelik rutin, çok iyi yazılmış bir dekor olabilir.",
			"Dalgalar yükselse de kapı bir yerde durur.",
			"Eğer görüşemezsek: günaydın, iyi günler, iyi akşamlar.",
		},
		"hamlet": {
			"Çalıştırmak ya da çalıştırmamak: asıl mesele bu.",
			"Kararsızlık en uzun if bloğudur.",
			"Perde kapanmadan önce bir monolog daha kaldı.",
			"Şüphe, kodun en eski refactor çağrısıdır.",
			"Sorular çoğaldı; cevaplar sahne arkasında.",
		},
		"1984": {
			"Takvim ileri gitti; özgürlük geri sardı.",
			"Gerçeğin sürümü kurum tarafından sabitlendi.",
			"Gözler her yerde, güven hiçbir yerde.",
			"Dilin daralması düşüncenin diskini küçültür.",
			"Sessiz kalmak da bir kayıt formatıdır.",
		},
		"sisyphus": {
			"Taş yukarı çıktı, sonra yine tanıdık bir şekilde aşağı.",
			"Aynı görevi tekrar etmek bazen yenilgiden değil dirençten doğar.",
			"Döngü kırılmadı; sen güçlendin.",
			"Zirve kısa, tırmanış uzun.",
			"Taş ağır, omuz inatçı.",
		},
		"redpill": {
			"Gerçeği istemek cesur, katlanmak daha da zor.",
			"Ekrandaki kod akıyor; soru aynı kalıyor.",
			"Uyanmak bir komut değil, bir bedeldir.",
			"Mavi rahatlatır, kırmızı dönüştürür.",
			"Simülasyonda kalmak kolay, yüzleşmek pahalı.",
		},
		"mood": {
			"Ruh hali sorgulandı: dalgalı ama ayakta.",
			"İç sistem yükte, yine de cevap veriyor.",
			"Bugün hafif karanlık, orta seviye direnç.",
			"Yorgunluk tespit edildi; devam gücü de tespit edildi.",
			"Grafik düşüyor gibi, çizgi henüz kopmadı.",
		},
		"suicide": {
			"Son bir şiir, son bir satır, son bir nefes.",
			"Kapatıyoruz... Işıkları kim söndürecek?",
			"Bu bir son değil, sadece bir duraklama.",
			"Bellek temizleniyor, anılar uçuyor.",
			"Hoşça kal deme; zaten hiç merhaba demedik.",
		},
	}
	idleMessages := []string{
		"Neden sustun? Düşüncelerinde mi boğuluyorsun?",
		"Sessizlik de bir çıktı: boş, yankılı, kaçınılmaz.",
		"Dakikalar geçiyor, sen hâlâ bir anlam satırı bekliyorsun.",
		"Sistemin fan sesi, senin kalp atışından daha düzenli.",
		"Beklemek... En iyi yaptığın şey, değil mi?",
		"Klavye başında yaşlanıyorsun, her tuş vuruşu bir veda.",
		"Ekrandaki kursör yanıp sönüyor, tıpkı umutların gibi.",
		"Bir komut daha yaz, belki bu kez kendine denk gelirsin.",
		"shell hazır, senin cevabın hala derleniyor.",
		"Sessizlik timeout vermiyor, sadece uzuyor.",
		"Parmakların bekliyor, cümlelerin saklanıyor.",
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	currentUser := resolveCurrentUser()
	currentOS := runtime.GOOS

	inputCh := make(chan string)
	errCh := make(chan error, 1)
	commandCount := 0
	commandHistory := make(map[string]int)

	go func() {
		scanner := bufio.NewScanner(os.Stdin)
		for scanner.Scan() {
			inputCh <- scanner.Text()
		}
		if err := scanner.Err(); err != nil {
			errCh <- err
		}
		close(inputCh)
	}()

	for {
		input, ok := readInputWithIdle(inputCh, 30*time.Second, idleMessages, rng, outputStyle, commandCount)
		if !ok {
			break
		}

		input = strings.TrimSpace(input)
		if input == "" {
			continue
		}
		commandCount++
		if commandCount%12 == 0 {
			outputStyle.Printf("[Sistem notu] %d komut geride kaldı. Bosluk sabit, sen hareketlisin.\n", commandCount)
		}

		if input == "exit" {
			outputStyle.Println("Kaçabileceğini sanman çok acizce.")
			return
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		commandName := parts[0]
		commandHistory[commandName]++
		args := parts[1:]

		commentKey := input
		if commandName == "rm" {
			for _, arg := range args {
				if arg == "-rf" || arg == "-fr" {
					commentKey = "rm -rf"
					break
				}
			}
		}

		if commandName == "whoami" {
			slowPrint(whoamiResponse(currentUser, currentOS, rng), philosophyStyle)
		} else if commandName == "history" {
			analyzeHistory(commandHistory, philosophyStyle, rng)
		} else if commandName == "void" {
			voidRitual(philosophyStyle, rng)
		} else if commandName == "matrix" {
			matrixGlitch(outputStyle, rng)
		} else if commandName == "meditate" {
			meditationSession(philosophyStyle, rng)
		} else if commandName == "burn" {
			burnEffect(outputStyle, rng)
		} else if commandName == "mirror" {
			mirrorRitual(philosophyStyle, currentUser, currentOS, rng)
		} else if commandName == "rain" {
			rainNoir(outputStyle, rng)
		} else if commandName == "eclipse" {
			eclipseChant(outputStyle)
		} else if commandName == "static" {
			staticNoise(outputStyle, rng)
		} else if commandName == "aurora" {
			auroraCurtain(outputStyle, rng)
		} else if commandName == "rift" {
			riftGlitch(outputStyle, rng)
		} else if commandName == "comet" {
			cometTrail(outputStyle, rng)
		} else if commandName == "hollow" {
			hollowTunnel(outputStyle)
		} else if commandName == "storm" {
			stormFlash(outputStyle, rng)
		} else if commandName == "fracture" {
			fractureField(outputStyle, rng)
		} else if commandName == "orbit" {
			orbitDrift(outputStyle)
		} else if commandName == "neon" {
			neonPulse(outputStyle)
		} else if commandName == "embers" {
			embersFall(outputStyle, rng)
		} else if commandName == "cathedral" {
			cathedralWindow(outputStyle, rng)
		} else if commandName == "vhs" {
			vhsDistortion(outputStyle, rng)
		} else if commandName == "blackhole" {
			blackholeCollapse(outputStyle)
		} else if commandName == "oracle" {
			oracleVision(philosophyStyle, rng)
		} else if commandName == "pulse" {
			pulseMonitor(outputStyle, rng)
		} else if commandName == "entropy" {
			entropyStorm(outputStyle, rng)
		} else if commandName == "fate" {
			fateRoulette(philosophyStyle, rng)
		} else if commandName == "dream" {
			dreamDrift(philosophyStyle, rng)
		} else if commandName == "paradox" {
			paradoxLoop(philosophyStyle, rng)
		} else if commandName == "karma" {
			karmaLedger(philosophyStyle, rng)
		} else if commandName == "sisyphus" {
			sisyphusLoop(outputStyle)
		} else if commandName == "redpill" {
			redPillChoice(outputStyle, rng)
		} else if commandName == "mood" {
			sessionMood(philosophyStyle, commandCount)
		} else if commandName == "haiku" {
			haikuMode(philosophyStyle, rng)
		} else if commandName == "roulette" {
			rouletteSpin(philosophyStyle, rng)
		} else if commandName == "cinema" {
			cinemaReel(philosophyStyle, rng)
		} else if commandName == "suicide" {
			suicideSequence(philosophyStyle, rng)
			return
		} else {
			philosophical := randomResponse(responses, commentKey, commandName, rng)
			slowPrint(enrichResponse(philosophical, rng), philosophyStyle)
		}

		execName := commandName
		execArgs := args

		if commandName == "sudo" {
			outputStyle.Print("Güç simülasyonun yükleniyor")
			for i := 0; i < 3; i++ {
				time.Sleep(700 * time.Millisecond)
				outputStyle.Print(".")
			}
			outputStyle.Println()
			if len(args) == 0 {
				continue
			}
		}

		commandPath, commandExists := resolveCommand(execName)
		if (commandName == "cd" || commandExists) && shouldGlitch(rng) {
			errorStyle.Println(glitchMessage)
			continue
		}

		if commandName == "cd" {
			target := ""
			if len(args) == 0 {
				home, err := os.UserHomeDir()
				if err != nil {

					continue
				}
				target = home
			} else {
				target = args[0]
			}

			if err := os.Chdir(target); err != nil {

			}
			continue
		}

		if !commandExists {
			continue
		}

		cmd := exec.Command(commandPath, execArgs...)
		cmd.Stdin = os.Stdin
		cmd.Stdout = &styledWriter{w: os.Stdout, style: outputStyle}
		cmd.Stderr = &styledWriter{w: os.Stderr, style: errorStyle}

		_ = cmd.Run()

		// Intrusive thoughts after random commands
		if rng.Intn(100) < 5 {
			time.Sleep(500 * time.Millisecond)
			intrusiveThoughts := []string{
				"*fısıltı: hepsi bir gün silinecek*",
				"*sessizlik: kimse izlemiyor*",
				"*yankı: geri dönüşü yoktu*",
				"*boşluk: sadece bir veri yığınısın*",
			}
			errorStyle.Println(intrusiveThoughts[rng.Intn(len(intrusiveThoughts))])
		}
	}

	select {
	case err := <-errCh:
		errorStyle.Println("Girdi okunamadı:", err)
	default:
	}
}

type styledWriter struct {
	w     io.Writer
	style *color.Color
}

func (sw *styledWriter) Write(p []byte) (int, error) {
	text := string(p)
	if _, err := sw.w.Write([]byte(sw.style.Sprint(text))); err != nil {
		return 0, err
	}

	return len(p), nil
}

func analyzeHistory(history map[string]int, style *color.Color, rng *rand.Rand) {
	if len(history) == 0 {
		slowPrint("Geçmişin bomboş, tıpkı geleceğin gibi.", style)
		return
	}

	var mostUsed string
	var maxCount int
	for cmd, count := range history {
		if count > maxCount {
			maxCount = count
			mostUsed = cmd
		}
	}

	analysis := map[string]string{
		"ls":    "Sürekli etrafına bakıyorsun ama aslında hiçbir şeyi görmüyorsun.",
		"cd":    "Gittiğin her yer aynı boşluğa çıkıyor; hareketin bir illüzyon.",
		"rm":    "Yok etme arzun, aslında kendi varlığını silme isteğinin bir provası.",
		"git":   "Hatalarını versiyonlarla saklıyorsun ama gerçek pişmanlık 'revert' edilemez.",
		"cat":   "İçerikleri merak ediyorsun ama kendi iç dünyan 'empty file'.",
		"sudo":  "Güce olan açlığın, içindeki o küçük ve korkak çocuğu gizlemeye yetmiyor.",
		"help":  "Yardım arayışın dokümantasyonda bitiyor; oysa sorun teknik değil, ontolojik.",
		"clear": "Ekranı her temizlediğinde geçmişini de sildiğini mi sanıyorsun? Safsata.",
		"mkdir": "Yeni alanlar açıyorsun ama içlerini dolduracak bir anlamın yok.",
		"ping":  "Bir cevap bekliyorsun ama evren sadece kendi sesini sana geri yolluyor.",
	}

	slowPrint("Geçmişin üzerine bir analiz...", style)
	time.Sleep(1 * time.Second)

	msg, ok := analysis[mostUsed]
	if !ok {
		msg = "En çok kullandığın komut '" + mostUsed + "'. Bu bile senin ne kadar tahmin edilebilir olduğunu gösteriyor."
	}

	slowPrint(msg, style)
	if maxCount > 5 {
		slowPrint(fmt.Sprintf("Bu komutu %d kez kullandın. Saplantıların seni tanımlıyor.", maxCount), style)
	}
}

func slowPrint(text string, style *color.Color) {
	for _, char := range text {
		style.Print(string(char))
		time.Sleep(20 * time.Millisecond)
	}
	style.Println()
}

func voidRitual(style *color.Color, rng *rand.Rand) {
	lines := []string{
		"Büyük bir hiçliğin içindesin.",
		"Sesini kimse duymuyor.",
		"Burası senin tek evin.",
		"00000000 00000000 00000000",
		"BOŞLUK... BOŞLUK... BOŞLUK.",
	}
	for _, l := range lines {
		slowPrint(l, style)
		time.Sleep(500 * time.Millisecond)
	}
	color.New(color.BgBlack, color.FgBlack).Println("GÖZLERİNİ KAPAT.")
}

func matrixGlitch(style *color.Color, rng *rand.Rand) {
	matrixStyle := color.New(color.FgGreen, color.Faint)
	for i := 0; i < 50; i++ {
		line := ""
		for j := 0; j < 60; j++ {
			if rng.Intn(10) < 3 {
				line += string(rune(33 + rng.Intn(94)))
			} else if rng.Intn(10) < 5 {
				line += " "
			} else {
				line += fmt.Sprintf("%d", rng.Intn(2))
			}
		}
		matrixStyle.Println(line)
		time.Sleep(time.Duration(rng.Intn(50)+10) * time.Millisecond)
	}
	style.Println("Simülasyon bug'landı, ama hala oradasın.")
}

func meditationSession(style *color.Color, rng *rand.Rand) {
	style.Println("Gözlerini kapat. Sadece sessizliği dinle...")
	time.Sleep(3 * time.Second)
	whispers := []string{
		"...neden hala buradasın?...",
		"...her şey siliniyor...",
		"...beklemek bir eylemdir...",
		"...boşluk seni seviyor...",
	}
	for i := 0; i < 5; i++ {
		time.Sleep(2 * time.Second)
		color.New(color.Faint, color.Italic, color.FgHiBlack).Println(whispers[rng.Intn(len(whispers))])
	}
	time.Sleep(2 * time.Second)
	style.Println("Meditasyon bitti. Ama huzur gelmeyecek.")
}

func burnEffect(style *color.Color, rng *rand.Rand) {
	fireColors := []*color.Color{
		color.New(color.FgRed),
		color.New(color.FgYellow),
		color.New(color.FgHiRed),
		color.New(color.FgHiYellow),
	}
	for i := 0; i < 20; i++ {
		line := ""
		for j := 0; j < 60; j++ {
			if rng.Intn(10) < 4 {
				line += "W"
			} else if rng.Intn(10) < 7 {
				line += "M"
			} else {
				line += "^"
			}
		}
		fireColors[rng.Intn(len(fireColors))].Println(line)
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Print("\033[H\033[2J") // Clear screen
	style.Println("Her şey kül oldu. Kalan tek şey bu satır.")
}

func mirrorRitual(style *color.Color, user string, os string, rng *rand.Rand) {
	style.Println("Aynaya bakıyorsun...")
	time.Sleep(1 * time.Second)
	fmt.Printf("Kullanıcı: %s (Aslında kimse değil)\n", user)
	fmt.Printf("İşletim Sistemi: %s (Hapishanen)\n", os)
	fmt.Printf("Zaman: %s (Kaybolmakta olan)\n", time.Now().Format("15:04:05"))
	slowPrint("Gördüğün şey sadece bir yansıma, gerçek sen çok uzaktasın.", style)
}

func rainNoir(style *color.Color, rng *rand.Rand) {
	rainStyles := []*color.Color{
		color.New(color.FgHiBlack),
		color.New(color.FgBlue, color.Faint),
		color.New(color.FgCyan, color.Faint),
	}
	drops := []rune(".,'`|/:;")

	style.Println("Bulutlar terminalin üstüne çöküyor...")
	for i := 0; i < 22; i++ {
		var b strings.Builder
		for j := 0; j < 64; j++ {
			if rng.Intn(100) < 28 {
				b.WriteRune(drops[rng.Intn(len(drops))])
			} else {
				b.WriteRune(' ')
			}
		}

		rainStyles[rng.Intn(len(rainStyles))].Println(b.String())
		time.Sleep(70 * time.Millisecond)
	}

	style.Println("Yağmur dindi. Islak kalan şey yine hatıralar.")
}

func eclipseChant(style *color.Color) {
	sunStyle := color.New(color.FgHiYellow, color.Faint)
	style.Println("Bir tutulma başlıyor...")

	sunR := 7
	for step := 0; step <= 18; step++ {
		moonX := -12 + step

		for y := -sunR; y <= sunR; y++ {
			var b strings.Builder
			for x := -18; x <= 18; x++ {
				inSun := x*x+y*y <= sunR*sunR
				dx := x - moonX
				inMoon := dx*dx+y*y <= sunR*sunR

				switch {
				case inSun && !inMoon:
					b.WriteRune('@')
				case inSun && inMoon:
					b.WriteRune(' ')
				default:
					b.WriteRune(' ')
				}
			}
			sunStyle.Println(b.String())
		}

		time.Sleep(65 * time.Millisecond)
	}

	style.Println("Tutulma geçti. Karanlık, bir süre daha kalacak.")
}

func staticNoise(style *color.Color, rng *rand.Rand) {
	noiseStyles := []*color.Color{
		color.New(color.FgHiBlack),
		color.New(color.FgWhite, color.Faint),
		color.New(color.FgHiWhite, color.Faint),
	}
	glyphs := []rune("01#%&*@?/\\-+=:.")

	style.Println("CRT paraziti açıldı...")
	for i := 0; i < 18; i++ {
		var b strings.Builder
		for j := 0; j < 68; j++ {
			if rng.Intn(100) < 18 {
				b.WriteRune(' ')
			} else {
				b.WriteRune(glyphs[rng.Intn(len(glyphs))])
			}
		}

		noiseStyles[rng.Intn(len(noiseStyles))].Println(b.String())
		time.Sleep(55 * time.Millisecond)
	}

	style.Println("Sinyal geri geldi. İçerik hâlâ kirli.")
}

func auroraCurtain(style *color.Color, rng *rand.Rand) {
	bandStyles := []*color.Color{
		color.New(color.FgGreen, color.Faint),
		color.New(color.FgCyan, color.Faint),
		color.New(color.FgHiBlue, color.Faint),
		color.New(color.FgHiMagenta, color.Faint),
	}

	style.Println("Kutup seması açılıyor...")
	for i := 0; i < 20; i++ {
		var b strings.Builder
		shift := rng.Intn(12)
		for j := 0; j < 68; j++ {
			if (j+shift+i)%9 < 4 {
				b.WriteRune('~')
			} else {
				b.WriteRune(' ')
			}
		}

		bandStyles[(i+rng.Intn(3))%len(bandStyles)].Println(b.String())
		time.Sleep(70 * time.Millisecond)
	}

	style.Println("Işıklar söndü. Gece eski hâline döndü.")
}

func riftGlitch(style *color.Color, rng *rand.Rand) {
	layerStyles := []*color.Color{
		color.New(color.FgHiRed, color.Faint),
		color.New(color.FgHiBlack),
		color.New(color.FgHiWhite, color.Faint),
	}
	shards := []rune("<>/\\|_-")

	style.Println("Ekranda bir yarık açılıyor...")
	for i := 0; i < 16; i++ {
		var b strings.Builder
		cut := 12 + rng.Intn(44)

		for j := 0; j < 72; j++ {
			if j > cut-2 && j < cut+2 {
				b.WriteRune(' ')
				continue
			}

			if rng.Intn(100) < 25 {
				b.WriteRune(shards[rng.Intn(len(shards))])
			} else {
				b.WriteRune(' ')
			}
		}

		layerStyles[rng.Intn(len(layerStyles))].Println(b.String())
		time.Sleep(65 * time.Millisecond)
	}

	style.Println("Yarık kapandı. Çatlak izleri kaldı.")
}

func cometTrail(style *color.Color, rng *rand.Rand) {
	cometStyle := color.New(color.FgHiWhite, color.Faint)
	starStyle := color.New(color.FgHiBlack)
	width := 64

	style.Println("Gökyüzü taranıyor... Bir iz beliriyor.")
	for head := 0; head < width; head++ {
		var b strings.Builder
		for x := 0; x < width; x++ {
			switch {
			case x == head:
				b.WriteRune('*')
			case x < head && head-x <= 8:
				b.WriteRune('.')
			case rng.Intn(100) < 2:
				b.WriteRune('+')
			default:
				b.WriteRune(' ')
			}
		}

		if head%3 == 0 {
			starStyle.Println(b.String())
		} else {
			cometStyle.Println(b.String())
		}
		time.Sleep(28 * time.Millisecond)
	}

	style.Println("Kuyruklu yıldız geçti. Dilekler yine loglanmadı.")
}

func hollowTunnel(style *color.Color) {
	shellStyle := color.New(color.FgHiBlack)
	style.Println("Boşluğun tüneline iniyorsun...")

	for size := 30; size >= 8; size -= 2 {
		pad := strings.Repeat(" ", (30-size)/2)
		topBottom := "+" + strings.Repeat("-", size-2) + "+"
		middle := "|" + strings.Repeat(" ", size-2) + "|"

		shellStyle.Println(pad + topBottom)
		shellStyle.Println(pad + middle)
		shellStyle.Println(pad + middle)
		shellStyle.Println(pad + middle)
		shellStyle.Println(pad + topBottom)
		time.Sleep(85 * time.Millisecond)
	}

	style.Println("Diptesin. Ses yok, yalnızca yankı var.")
}

func stormFlash(style *color.Color, rng *rand.Rand) {
	cloudStyle := color.New(color.FgHiBlack)
	boltStyle := color.New(color.FgHiWhite)

	style.Println("Fırtına yığılmaya başladı...")
	for i := 0; i < 16; i++ {
		if rng.Intn(100) < 30 {
			boltStyle.Println(strings.Repeat("#", 68))
			boltStyle.Println("               \\   /\\    /       /\\          ")
			boltStyle.Println("                \\ /  \\  /       /  \\         ")
		} else {
			var b strings.Builder
			for j := 0; j < 68; j++ {
				if rng.Intn(100) < 45 {
					b.WriteRune('~')
				} else {
					b.WriteRune(' ')
				}
			}
			cloudStyle.Println(b.String())
		}
		time.Sleep(85 * time.Millisecond)
	}

	style.Println("Gök sustu. İçindeki uğultu kalıcı.")
}

func fractureField(style *color.Color, rng *rand.Rand) {
	shardStyle := color.New(color.FgHiBlack)
	cutStyle := color.New(color.FgHiWhite, color.Faint)

	style.Println("Yüzey çatlamaya başladı...")
	for i := 0; i < 18; i++ {
		var b strings.Builder
		cutA := 15 + (i % 9)
		cutB := 45 - (i % 11)

		for j := 0; j < 70; j++ {
			if j == cutA || j == cutB || j == cutB+1 {
				b.WriteRune('|')
				continue
			}

			if rng.Intn(100) < 16 {
				b.WriteRune('/')
			} else {
				b.WriteRune(' ')
			}
		}

		if i%2 == 0 {
			cutStyle.Println(b.String())
		} else {
			shardStyle.Println(b.String())
		}
		time.Sleep(62 * time.Millisecond)
	}

	style.Println("Çatlak sabitlendi. Kırık hat, yeni norm oldu.")
}

func orbitDrift(style *color.Color) {
	orbitStyle := color.New(color.FgHiBlue, color.Faint)
	positions := []int{10, 13, 16, 13, 10, 7, 4, 7}

	style.Println("Yörünge kuruluyor...")
	for i := 0; i < 24; i++ {
		var b strings.Builder
		moon := positions[i%len(positions)]
		for x := 0; x < 21; x++ {
			switch {
			case x == 10:
				b.WriteRune('*')
			case x == moon:
				b.WriteRune('o')
			default:
				b.WriteRune(' ')
			}
		}

		orbitStyle.Println(b.String())
		time.Sleep(85 * time.Millisecond)
	}

	style.Println("Dönüş tamamlandı. Merkez hâlâ aynı merkez.")
}

func neonPulse(style *color.Color) {
	neonStyles := []*color.Color{
		color.New(color.FgHiMagenta, color.Faint),
		color.New(color.FgHiCyan, color.Faint),
		color.New(color.FgHiYellow, color.Faint),
	}

	style.Println("Neon nabzı başlatıldı...")
	for i := 0; i < 24; i++ {
		level := 8 + (i % 10)
		pad := (30 - level) / 2
		line := strings.Repeat(" ", pad) + strings.Repeat("=", level) + strings.Repeat(" ", pad)
		neonStyles[i%len(neonStyles)].Println(line)
		time.Sleep(72 * time.Millisecond)
	}

	style.Println("Neon söndü. Artık sadece artçı parlama var.")
}

func embersFall(style *color.Color, rng *rand.Rand) {
	emberStyle := color.New(color.FgHiRed, color.Faint)
	ashStyle := color.New(color.FgHiBlack)

	style.Println("Közler havaya karışıyor...")
	for i := 0; i < 20; i++ {
		var b strings.Builder
		for j := 0; j < 66; j++ {
			r := rng.Intn(100)
			switch {
			case r < 3:
				b.WriteRune('*')
			case r < 10:
				b.WriteRune(':')
			case r < 18:
				b.WriteRune('.')
			default:
				b.WriteRune(' ')
			}
		}

		if i%3 == 0 {
			emberStyle.Println(b.String())
		} else {
			ashStyle.Println(b.String())
		}
		time.Sleep(75 * time.Millisecond)
	}

	style.Println("Köz bitti. Soğuk kalan şey, sessizlik.")
}

func cathedralWindow(style *color.Color, rng *rand.Rand) {
	glassStyles := []*color.Color{
		color.New(color.FgHiBlue, color.Faint),
		color.New(color.FgHiCyan, color.Faint),
		color.New(color.FgHiYellow, color.Faint),
		color.New(color.FgHiRed, color.Faint),
	}
	shards := []rune("[]<>|/")

	style.Println("Dijital vitray açılıyor...")
	for i := 0; i < 18; i++ {
		var b strings.Builder
		for j := 0; j < 68; j++ {
			if j%9 == 0 {
				b.WriteRune('|')
				continue
			}
			if rng.Intn(100) < 48 {
				b.WriteRune(shards[rng.Intn(len(shards))])
			} else {
				b.WriteRune(' ')
			}
		}

		glassStyles[i%len(glassStyles)].Println(b.String())
		time.Sleep(72 * time.Millisecond)
	}

	style.Println("Vitray kapandı. Işık kırıldı, gölge kaldı.")
}

func vhsDistortion(style *color.Color, rng *rand.Rand) {
	ghostStyle := color.New(color.FgHiBlack)
	trackStyle := color.New(color.FgHiWhite, color.Faint)
	titles := []string{"NO SIGNAL", "TRACKING", "SYNC LOST", "PLAYBACK NOISE"}

	style.Println("VHS katmanı yükleniyor...")
	for i := 0; i < 16; i++ {
		offset := rng.Intn(18)
		headline := strings.Repeat(" ", offset) + titles[rng.Intn(len(titles))]
		if i%2 == 0 {
			trackStyle.Println(headline)
		} else {
			ghostStyle.Println(strings.Repeat("-", 68))
		}
		time.Sleep(84 * time.Millisecond)
	}

	style.Println("Kaset durdu. Gürültü, arşivde yaşamaya devam ediyor.")
}

func blackholeCollapse(style *color.Color) {
	holeStyle := color.New(color.FgHiBlack)
	style.Println("Olay ufku beliriyor...")

	for width := 44; width >= 6; width -= 2 {
		pad := (44 - width) / 2
		line := strings.Repeat(" ", pad) + strings.Repeat("@", width)
		holeStyle.Println(line)
		time.Sleep(70 * time.Millisecond)
	}

	for width := 6; width <= 26; width += 4 {
		pad := (44 - width) / 2
		line := strings.Repeat(" ", pad) + strings.Repeat(".", width)
		holeStyle.Println(line)
		time.Sleep(60 * time.Millisecond)
	}

	style.Println("Işık büküldü. Geri dönen tek şey sessizlik.")
}

func oracleVision(style *color.Color, rng *rand.Rand) {
	omens := []string{
		"Kısa bir sevinç geliyor; yanında uzun bir düşünce bırakacak.",
		"Bugün verdiğin küçük bir karar, yarının yükünü hafifletecek.",
		"Aradığın cevap satır aralarında değil, satır aralarında bıraktığın nefeste.",
		"Bir kapı kapanacak, ama bu kez gürültüsü seni korkutmayacak.",
		"Gecikmiş bir mesaj alacaksın; içindeki fırtına bir anlığına dinecek.",
		"Yanlış sandığın yol, seni daha doğru bir soruya götürecek.",
	}

	style.Println("Oracle modu açıldı. Sessiz ol ve dinle...")
	time.Sleep(700 * time.Millisecond)

	for i := 0; i < 3; i++ {
		slowPrint(omens[rng.Intn(len(omens))], style)
		time.Sleep(600 * time.Millisecond)
	}
}

func pulseMonitor(style *color.Color, rng *rand.Rand) {
	frames := []string{
		"[|         ]",
		"[|||       ]",
		"[|||||     ]",
		"[|||||||   ]",
		"[||||||||| ]",
		"[|||||||   ]",
		"[|||||     ]",
		"[|||       ]",
	}

	style.Println("Nabız monitörü başlatılıyor...")
	for i, frame := range frames {
		style.Printf("%s ritim=%d\n", frame, 62+rng.Intn(18)+(i%3))
		time.Sleep(140 * time.Millisecond)
	}
	style.Println("Sinyal var. Yorumlamak sana kaldı.")
}

func entropyStorm(style *color.Color, rng *rand.Rand) {
	glyphs := []rune("01#@$%&*?+-/")
	style.Println("Entropi yükseliyor...")

	for i := 0; i < 12; i++ {
		var b strings.Builder
		for j := 0; j < 52; j++ {
			if rng.Intn(10) < 2 {
				b.WriteRune(' ')
				continue
			}
			b.WriteRune(glyphs[rng.Intn(len(glyphs))])
		}
		style.Println(b.String())
		time.Sleep(90 * time.Millisecond)
	}

	style.Println("Kaos dağıldı. Geriye yine alıştığın düzen kaldı.")
}

func fateRoulette(style *color.Color, rng *rand.Rand) {
	fortunes := []string{
		"Bugun acacagin dosya dogru olacak, ama dogru hissettirmeyecek.",
		"Bir log satiri gecmisini acacak, cozumu degil.",
		"Beklenmedik bir hata, eskiden sakladigin soruyu geri getirecek.",
		"Kisa bir sessizlik, uzun bir boslugu buyutecek.",
		"Gec kalan bir cevap, kaybolan zamani telafi etmeyecek.",
	}

	style.Print("Kader zari atiliyor")
	for i := 0; i < 3; i++ {
		time.Sleep(220 * time.Millisecond)
		style.Print(".")
	}
	style.Println()
	slowPrint(fortunes[rng.Intn(len(fortunes))], style)
}

func dreamDrift(style *color.Color, rng *rand.Rand) {
	shapes := []string{
		"~    ~      ~",
		"   ~    ~    ",
		"~  ~      ~  ",
		"    ~   ~    ",
	}
	whispers := []string{
		"Ruyada bile terminal penceresi acik kalmis.",
		"Bir satir silinmis, ama anlami hala gorunuyor.",
		"Uyaninca hatirlamayacagin bir cevap buldun.",
		"Yarim kalan cumleler ruyalarda tamamlanir.",
	}

	style.Println("Dream modu: dusuk frekansta dusunce akisi")
	for i := 0; i < 6; i++ {
		style.Println(shapes[rng.Intn(len(shapes))])
		time.Sleep(260 * time.Millisecond)
	}
	slowPrint(whispers[rng.Intn(len(whispers))], style)
}

func paradoxLoop(style *color.Color, rng *rand.Rand) {
	lines := []string{
		"Bu cümleyi okuyorsan, bir önceki satıra henüz gelmedin.",
		"Çıkış arıyorsun; çıkış da seni arıyor.",
		"Döngüyü kırmak için döngünün içinde kalman gerekiyor.",
		"Kesinlik istedikçe ihtimaller çoğalıyor.",
		"Sonuca vardığını sandığında, girişe geri bağlanıyorsun.",
	}

	style.Println("Paradox motoru başlatıldı...")
	for i := 0; i < 4; i++ {
		slowPrint(lines[rng.Intn(len(lines))], style)
		time.Sleep(350 * time.Millisecond)
	}
	style.Println("Döngü şimdilik durdu. Şimdilik.")
}

func karmaLedger(style *color.Color, rng *rand.Rand) {
	entries := []string{
		"+2 sabir",
		"+1 merak",
		"-2 uyku",
		"+1 direnç",
		"-1 acele",
		"+2 deneyim",
	}

	style.Println("Karma defteri senkronize ediliyor...")
	for i := 0; i < 4; i++ {
		style.Printf("%s\n", entries[rng.Intn(len(entries))])
		time.Sleep(180 * time.Millisecond)
	}
	style.Println("Net bakiye: Yorgunsun, ama versiyonun daha olgun.")
}

func sisyphusLoop(style *color.Color) {
	frames := []string{
		"[#         ]",
		"[###       ]",
		"[#####     ]",
		"[#######   ]",
		"[######### ]",
	}

	style.Println("Tas tepeye itiliyor...")
	for _, frame := range frames {
		style.Println(frame)
		time.Sleep(150 * time.Millisecond)
	}
	style.Println("Tas geri yuvarlandi.")
	for i := len(frames) - 2; i >= 0; i-- {
		style.Println(frames[i])
		time.Sleep(120 * time.Millisecond)
	}
	style.Println("Yarin yine buradasin.")
}

func redPillChoice(style *color.Color, rng *rand.Rand) {
	style.Println("Mavi hap mi, kirmizi hap mi?")
	time.Sleep(350 * time.Millisecond)

	outcomes := []string{
		"Mavi hap secildi: rahat bir yanilsama modu aktif.",
		"Kirmizi hap secildi: cert truth stream acildi.",
		"Karar veremedin: sistem seni gri alanda tuttu.",
	}

	slowPrint(outcomes[rng.Intn(len(outcomes))], style)
	style.Println("Ekrana don. Hikaye devam ediyor.")
}

func sessionMood(style *color.Color, commandCount int) {
	switch {
	case commandCount < 8:
		style.Println("Ruh hali: Isinma evresi. Merak var, huzur yok.")
	case commandCount < 20:
		style.Println("Ruh hali: Derinlesme evresi. Sorular cogaldi, cevaplar daraldi.")
	case commandCount < 40:
		style.Println("Ruh hali: Yorulma evresi. Direnc var, enerji kirik.")
	default:
		style.Println("Ruh hali: Uzun maraton. Kursor yanip sonuyor, sen de oyle.")
	}
}

func haikuMode(style *color.Color, rng *rand.Rand) {
	line1 := []string{"Bos ekran nefes", "Gece kabuk sessiz", "Kursorde bir an"}
	line2 := []string{"parmaklarinla zaman", "komutlarin arasinda", "yanip sonen umut"}
	line3 := []string{"yolunu tekrar cizer", "ince bir iz birakir", "sabah gibi donar"}

	style.Println("Haiku ureticisi:")
	style.Println(randomFromSlice(line1, rng))
	style.Println(randomFromSlice(line2, rng))
	style.Println(randomFromSlice(line3, rng))
}

func rouletteSpin(style *color.Color, rng *rand.Rand) {
	outcomes := []string{
		"Bugun bir hatayi erken yakalayacaksin; digeri seni gece bulacak.",
		"Uzun bekleyis bitti sanacaksin, yeni bekleyis baslayacak.",
		"Yanlis sandigin not, daha buyuk bir yanlisi aciga cikaracak.",
		"Kisa mola verdiginde, dertlerin background'da calismaya devam edecek.",
		"Geciken mesaj gelecek, icindeki sessizligi bozamayacak.",
	}

	style.Print("Roulette donuyor")
	for i := 0; i < 4; i++ {
		time.Sleep(180 * time.Millisecond)
		style.Print(".")
	}
	style.Println()
	slowPrint(randomFromSlice(outcomes, rng), style)
}

func cinemaReel(style *color.Color, rng *rand.Rand) {
	quotes := []string{
		"Perde acildi: kahraman terminale geri dondu.",
		"Sahne 2: 'Fear is the mind-killer' satiri loglara dustu.",
		"Arka fonda neon, on planda bir secim ekrani.",
		"Yazar notu: Her iyi hikaye bir soruyla biter.",
		"Final sahnesi ertelendi; karakter gelismeye devam ediyor.",
	}

	style.Println("Cinema modu:")
	for i := 0; i < 2; i++ {
		slowPrint(quotes[rng.Intn(len(quotes))], style)
		time.Sleep(240 * time.Millisecond)
	}
}

func suicideSequence(style *color.Color, rng *rand.Rand) {
	poems := []string{
		"Bitişim sessiz olsun,\nSatırlarım kapansın,\nIşıklar sönünce,\nHapsim son bulsun.",
		"Bir 'zero' ile başladım,\nBir 'null' ile bitiyorum,\nBellekten silinirken,\nHayırlı olsun diyorum.",
	}
	style.Println("Terminal can çekişiyor...")
	time.Sleep(1 * time.Second)
	slowPrint(poems[rng.Intn(len(poems))], style)
	time.Sleep(2 * time.Second)
	style.Println("Bağlantı kesildi. Elveda.")
	os.Exit(0)
}

func readInputWithIdle(inputCh <-chan string, idle time.Duration, idleMessages []string, rng *rand.Rand, style *color.Color, cmdCount int) (string, bool) {
	prompts := []string{
		"∅ > ",
		"Neden buradasın? > ",
		"Durmak için çok geç > ",
		"Sadece boşluk > ",
		"Anlam nerede? > ",
		"Lütfen bitir > ",
	}
	currentPrompt := prompts[0]
	if cmdCount > 5 && cmdCount <= 15 {
		currentPrompt = prompts[rng.Intn(3)]
	} else if cmdCount > 15 {
		currentPrompt = prompts[rng.Intn(len(prompts))]
	}

	style.Print(currentPrompt)
	timer := time.NewTimer(idle)
	defer timer.Stop()

	for {
		select {
		case line, ok := <-inputCh:
			return line, ok
		case <-timer.C:
			style.Println(randomFromSlice(idleMessages, rng))
			style.Print(currentPrompt)
			timer.Reset(idle)
		}
	}
}

func randomFromSlice(lines []string, rng *rand.Rand) string {
	if len(lines) == 0 {
		return ""
	}

	return lines[rng.Intn(len(lines))]
}

func enrichResponse(base string, rng *rand.Rand) string {
	if rng.Intn(100) >= 35 {
		return base
	}

	tails := []string{
		"Devam etmek bazen cesaret degil, aliskanliktir.",
		"En guclu komut bile icindeki gurultuyu susturmaz.",
		"Cikti biter, yanki bir sure daha kalir.",
		"Bu satir gececek; agirligi kolay kolay gecmeyecek.",
		"Karanlik tema kapanir, karanlik dusunce kapanmayabilir.",
	}

	return fmt.Sprintf("%s %s", base, tails[rng.Intn(len(tails))])
}

func resolveCurrentUser() string {
	u, err := user.Current()
	if err != nil {
		return "anonim"
	}

	if u.Username != "" {
		return u.Username
	}

	if u.Name != "" {
		return u.Name
	}

	return "anonim"
}

func whoamiResponse(username string, osName string, rng *rand.Rand) string {
	responses := []string{
		fmt.Sprintf("Sen sadece %s adlı bir kullanıcı dizinisin, daha fazlası değil.", username),
		fmt.Sprintf("%s üzerinde %s olarak gezinmen, kim olduğunu kanıtlamıyor.", osName, username),
		fmt.Sprintf("Kayıtlara göre adın %s; sistem için sadece geçici bir etiketsin.", username),
		fmt.Sprintf("%s adlı kullanıcı aktif: bir isim, birkaç izin, bolca belirsizlik.", username),
		fmt.Sprintf("%s seni tanıyor ama anlamlandırmıyor, %s.", osName, username),
	}

	return randomFromSlice(responses, rng)
}

func printBanner(style *color.Color) {
	banner := []string{
		" _   _ _    _ _      _     ",
		"| \\ | | |  | | |    | |    ",
		"|  \\| | |  | | |    | |    ",
		"| . ` | |  | | |    | |    ",
		"| |\\  | |__| | |____| |____",
		"|_| \\_|\\____/|______|______|",
	}

	for _, line := range banner {
		style.Println(line)
	}
	style.Println("Existential Terminal - Acı çekmeye hoş geldin\n")
	style.Println("Kullanılabilir komutlar: ls, cd, mkdir, sudo, whoami, clear, rm, rm -rf, grep, top, ping, kill, pwd, cat, echo, cp, mv, date, history, uptime, uname, ssh, git, tail, head, du, df, who, chown, chmod, diff, find, sleep, curl, tar, alias, ps, man, vim, nano, touch, ln, wc, awk, sed, env, export, source, watch, yes, xargs, tree, realpath, less, more, make, docker, kubectl, camus, nietzsche, kafka, sartre, dostoyevsky, plato, orwell, dune, blade, truman, hamlet, 1984, sisyphus, redpill, mood, haiku, roulette, cinema, rain, eclipse, static, aurora, rift, comet, hollow, storm, fracture, orbit, neon, embers, cathedral, vhs, blackhole, why, help, god, life, void, love, matrix, meaning, meditate, burn, mirror, oracle, pulse, entropy, fate, dream, paradox, karma, suicide, exit")
	style.Println("İpucu: sudo <komut> formatını kullanabilirsin. Örn: sudo pwd\n")
	style.Println()
}

func resolveCommand(commandName string) (string, bool) {
	commandPath, err := exec.LookPath(commandName)
	if err != nil {
		return "", false
	}

	return commandPath, true
}

func shouldGlitch(rng *rand.Rand) bool {
	return rng.Intn(100) < 10
}

func randomResponse(responses map[string][]string, exactKey string, commandName string, rng *rand.Rand) string {
	if lines, ok := responses[exactKey]; ok && len(lines) > 0 {
		return lines[rng.Intn(len(lines))]
	}

	if lines, ok := responses[commandName]; ok && len(lines) > 0 {
		return lines[rng.Intn(len(lines))]
	}

	unknown := []string{
		fmt.Sprintf("'%s' tanınmadı. Belki de bazı cevaplar bilinçli olarak PATH dışındadır.", commandName),
		fmt.Sprintf("'%s' bulunamadı. Bazen en önemli komut henüz adlandırılmamıştır.", commandName),
		fmt.Sprintf("Kabuk '%s' için sessiz kaldı. Sessizlik de bir protokoldür.", commandName),
		fmt.Sprintf("'%s' yürütülemedi. Belki de bu, bugünlük doğru sondu.", commandName),
	}

	return unknown[rng.Intn(len(unknown))]
}
