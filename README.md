# Existential Terminal (ET)

> "Dizindeki her dosya da senin gibi geçici bir iz."

`Existential Terminal`, sadece komutları çalıştıran bir kabuk (shell) değil, her tuş vuruşunda varoluşun anlamsızlığını yüzüne vuran dijital bir melankoli simülasyonudur.

## ∅ Nedir?

Bu terminal, standart Linux/Unix komutlarını anlar ve çalıştırır. Ancak her komuttan sonra size teknik bir çıktıdan ziyade, o komutun evrendeki beyhudeliğini hatırlatan felsefi ve karanlık yanıtlar verir. Sessiz kaldığınızda ise kendi kendine mırıldanmaya başlar.

## ∅ Özellikler

- **Felsefi Yanıtlar:** `ls`, `cd`, `rm -rf`, `sudo` gibi 40'tan fazla komut için özel olarak hazırlanmış, varoluşsal sancı içeren yanıtlar.
- **Yavaş Yazım Efekti:** Yanıtlar, sanki terminal her harfte bir iç çekiyormuş gibi yavaşça ekrana dökülür.
- **Dinamik Sorgulama:** Siz komut yazdıkça, terminalin size olan bakış açısı (prompt) değişir (`∅ > `'dan `Lütfen bitir > `'e).
- **Özel Ritüeller:**
    - `matrix`: Simülasyonun çöküşünü yeşil piksellerle izleyin.
    - `void`: Hiçliğin içine kısa bir yolculuk yapın.
    - `burn`: Geçmişi ve ekranı alevlerle küle çevirin.
    - `meditate`: Karanlığın fısıltıları eşliğinde 10 saniyelik zorunlu sessizlik.
    - `mirror`: Aynadaki o yorgun yabancıyla tanışın.
    - `suicide`: Sistemin varlığına trajik bir şiirle son verin.

## ∅ Kurulum

Bu boşluğa dahil olmak için sisteminizde [Go](https://golang.org/) kurulu olmalıdır.

```bash
git clone https://github.com/kullaniciadi/existential-terminal.git
cd existential-terminal
go run .
```

## ∅ Bağımlılıklar

Bu projenin melankolik renk paleti [fatih/color](https://github.com/fatih/color) kütüphanesi ile sağlanmaktadır.

## ∅ Lisans

Bu proje MIT lisansı altındadır. Yani bu hiçliği istediğiniz gibi kopyalayabilir, değiştirebilir ve dağıtabilirsiniz. Sonuçta hiçbir şey kalıcı değil.

---
*Dikkat: Bu terminal kendinizi sadece bir 'process' gibi hissetmenize neden olabilir.*


```bash
go build -o et .
```

Windows icin:

```bash
go build -o et.exe .
```

## Calistirma

```bash
go run .
```

veya derlenmis binary ile:

```bash
./et
```

## Temel Kullanim

Prompt su sekildedir:

```text
∅ >
```

Ornek komutlar:
- `ls`
- `cd ..`
- `whoami`
- `grep`, `ping`, `top`, `kill`
- `sudo <komut>`
- `exit`

## Davranislar

- Komutlardan once felsefi bir yorum basilir.
- Komutlar gercek sistem komutu olarak calistirilir.
- `cd` komutu gercekten dizin degistirir.
- `whoami` komutu kullanici ve OS bilgisini kullanarak kisisel bir cikti uretir.
- 30 saniye boyunca giris yoksa idle mesaji basilir.
- `%10` olasilikla glitch tetiklenir ve gecerli komut iptal edilir.
- `sudo` girildiginde 2 saniye bekleme + "Guc simulasyonun yukleniyor..." mesaji verilir.

## Not

- Bu terminal mizahi/karanlik bir tema ile tasarlanmistir.
- Bazi komutlar calistigin ortamda mevcut degilse beklenen sekilde hata verebilir.


![alt text](image.png)
