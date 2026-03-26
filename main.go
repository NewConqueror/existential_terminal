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
		},
		"matrix": {
			"Rengi yeşil yapsan da, hala bir simülasyondasın ve hala yalnızsın.",
			"Mavi hap, kırmızı hap... İkisi de aynı kernel panik'e çıkıyor.",
			"Gerçeklik, çok kötü yazılmış bir kod bloğudur.",
			"Seçilmiş kişi olsan bile, sadece bir değişken ismisin.",
			"Kaçış yok, sadece 'infinite loop'lar var.",
		},
		"meaning": {
			"42? Hayır, sadece rastgele bir sayı.",
			"Anlam, bir yorum satırıdır; programın çalışması için gerekli değildir.",
			"Boşuna arama, o dosya çoktan silindi ve üzerine rastgele veriler yazıldı.",
			"Anlam dediğin şey, bir 'placeholder' metinden ibaret.",
			"Soru yanlış, cevap ise zaten yok.",
		},
		"mirror": {
			"Aynaya bakıyorsun ama gördüğün sadece bir grup piksel.",
			"Bu sen misin, yoksa sadece bir 'process' mi?",
			"Yüzündeki yorgunluk, ekranın radyasyonu kadar gerçek.",
			"Kimi kandırıyorsun? O yansımanın içi bomboş.",
			"Ayna kırıldı; 7 yıl değil, bir ömür boyu anlamsızlık.",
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
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	currentUser := resolveCurrentUser()
	currentOS := runtime.GOOS

	inputCh := make(chan string)
	errCh := make(chan error, 1)
	commandCount := 0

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

		if input == "exit" {
			outputStyle.Println("Kaçabileceğini sanman çok acizce.")
			return
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		commandName := parts[0]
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
		} else if commandName == "suicide" {
			suicideSequence(philosophyStyle, rng)
			return
		} else {
			philosophical := randomResponse(responses, commentKey, commandName, rng)
			slowPrint(philosophical, philosophyStyle)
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
	style.Println("Kullanılabilir komutlar: ls, cd, mkdir, sudo, whoami, clear, rm -rf, grep, top, ping, kill, pwd, cat, echo, cp, mv, date, history, uptime, uname, ssh, git, tail, head, du, df, who, chown, chmod, diff, find, sleep, curl, tar, alias, why, help, god, life, void, love, matrix, meaning, meditate, burn, mirror, suicide, exit")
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

	return "Yine bir komut, yine ertelenen bir anlam arayışı."
}
