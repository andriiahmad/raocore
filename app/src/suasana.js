// Suasana hati Rao: ekspresi dasar, warna halo (putaran hue), dan ucapannya.
export const SUASANA = {
  senang:  { judul: "Rao senang",      eks: "biasa",  hue: 0,   ucap: () => "Semua aman. Main, yuk!" },
  ngantuk: { judul: "Rao ngantuk",     eks: "kantuk", hue: 45,  ucap: s => `Sudah ${s.hari} hari belum tidur (reboot)...` },
  meriang: { judul: "Rao meriang",     eks: "sedih",  hue: -75, ucap: s => `Ada ${s.update} update belum dipasang.` },
  sesak:   { judul: "Rao sesak",       eks: "kaget",  hue: 95,  ucap: s => `RAM tinggal ${s.ram}%!` },
  panas:   { judul: "Rao kepanasan",   eks: "pusing", hue: 185, ucap: s => `Panas! SSD ${s.suhu} °C.` },
  kenyang: { judul: "Rao kekenyangan", eks: "kantuk", hue: 220, ucap: s => `Disk sudah ${s.disk}%. Kenyang banget...` },
  sakit:   { judul: "Rao sakit",       eks: "pusing", hue: 165, ucap: () => "Ada yang rusak. Cek SSD dan service." },
};

export const TIDUR = { judul: "Rao tidur", eks: "kedip", hue: 45, ucap: () => "Zzz..." };

// Jam 22.00 sampai 06.00 menurut jam perangkat yang membuka halaman.
// Tidur karena lama tanpa aktivitas. Kalimat pamitnya dari UCAPAN.santai.
export const TIDUR_SANTAI = { judul: "Rao tidur", eks: "kedip", ucap: () => "Zzz..." };

export const sudahMalam = (jam = new Date().getHours()) => jam >= 22 || jam < 6;

export const waktuLangit = (jam = new Date().getHours()) =>
  sudahMalam(jam) ? "malam" : jam < 10 ? "pagi" : jam < 16 ? "siang" : "sore";

export function pilih(s) {
  if (!s.ssd_ok || s.gagal > 0) return "sakit";
  if (s.disk >= 80) return "kenyang";
  if (s.suhu >= 55) return "panas";
  if (s.ram < 15) return "sesak";
  if (s.update > 50) return "meriang";
  if (s.hari >= 30) return "ngantuk";
  return "senang";
}

export const acak = daftar => daftar[Math.floor(Math.random() * daftar.length)];

// Ucapan saat diangkat; wajahnya tetap > < dari gambar aslinya.
export const DIANGKAT = [
  "Jangan ditarik~!", "Hyaaa!", "Turunkan akuu!", "Eh?! Aku terbang!", "Tinggi banget!",
  "Mau dibawa ke mana?", "Huhu, turunin...", "Wiiii~!", "Jangan diliatin~",
];
export const DIKOCOK = ["Pu-pusing...", "Stop, mual!", "Dunia berputar~"];

// Upload/download di atas ambang ini (KB/s) membangunkan Rao.
export const AMBANG_TRANSFER = 500;
export const TRANSFER = {
  unduh: ["Wah, ada yang lagi diunduh!", "Download masuk, Rao bangun!"],
  unggah: ["Ada yang lagi diunggah!", "Upload jalan, Rao awasi, ya."],
};

export const UCAPAN = {
  kepala: ["Hehe, enak.", "Lagi, dong!", "Nyaman banget...", "Makasih ya."],
  geli: ["G-geli! Sudah, sudah!", "Malu tahu..."],
  telinga: ["Hei! Telingaku sensitif!", "Jangan ditarik, ya!"],
  halo: ["Wuaa, haloku muter!", "Pusing lihatnya!"],
  badan: ["Hup!", "Lompat!", "Yeay!"],
  // Celoteh saat server tenang.
  iseng: [
    "Tidak ada tugas? Temani Rao ngobrol, yuk!",
    "Server sedang sepi, jangan lupa Rao di sini.",
    "Rao sedang menjaga server. Kamu istirahat saja.",
    "Semuanya tenang, belum ada yang perlu dikhawatirkan.",
  ],
  // Saat sudah lama tidak ada aktivitas.
  santai: [
    "Rao lagi santai, server juga sedang tenang.",
    "Hmm... sepertinya belum ada yang perlu dikerjakan.",
    "Server aman, Rao boleh tidur sebentar?",
    "CPU adem, RAM santai, Rao juga ikut santai.",
  ],
};

export const laporan = s => [
  `Disk terpakai ${s.disk}%. ${s.disk < 80 ? "Masih lega!" : "Mulai sesak."}`,
  `RAM tersedia ${s.ram}%. ${s.ram >= 15 ? "Bisa napas." : "Sesak!"}`,
  `SSD ${s.suhu} °C, ${s.ssd_ok ? "sehat." : "ada masalah!"}`,
  s.update ? `${s.update} update menunggu dipasang.` : "Semua paket sudah baru!",
  `Sudah ${s.hari} hari tanpa reboot.`,
  s.gagal ? `${s.gagal} service gagal!` : "Tidak ada service yang gagal.",
];
