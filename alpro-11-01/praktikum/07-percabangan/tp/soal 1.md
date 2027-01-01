- if: Mengevaluasi satu kondisi boolean; blok di dalamnya hanya dijalankan jika kondisi bernilai true, dan tidak ada jalur cadangan jika false.
- if-else: Menyediakan dua cabang mutually exclusive—satu blok jika kondisi true, dan blok else jika false.
- else if: Menyambungkan beberapa kondisi secara berurutan dari atas ke bawah; blok pertama yang bernilai true dieksekusi, lalu sisanya dilewati.
- switch: Lebih ringkas untuk mencocokkan satu ekspresi terhadap banyak nilai (case) atau mengevaluasi beberapa kondisi ekspresi boolean (tanpa ekspresi di kepala switch), dilengkapi default bila tidak ada yang cocok.

 Perbedaan Switch Go dibanding Java:
1. Default break otomatis (tidak fallthrough): Di Go, eksekusi otomatis berhenti setelah satu case selesai tanpa perlu menulis break; untuk lanjut ke case berikutnya harus eksplisit memakai fallthrough. Di Java, fallthrough adalah perilaku bawaan sehingga lupa menulis break sering memicu bug.
2. Fleksibilitas ekspresi & rentang kondisi: switch di Go mendukung expressionless switch (kondisi relasional/boolean di tiap case, seperti case x > 0:), beberapa nilai dipisah koma dalam satu case, serta tipe string; di Java switch tradisional terbatas pada pencocokan nilai konstan/tipe yang diizinkan (dan baru pada versi modern memiliki fitur pattern/rule switch yang tetap berbeda sintaksnya).