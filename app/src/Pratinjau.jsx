import { useEffect, useState } from "react";
import { createPortal } from "react-dom";

const JENIS = {
  gambar: ["png", "jpg", "jpeg", "gif", "webp", "bmp", "avif"],
  video: ["mp4", "m4v", "webm", "ogv", "mov", "mkv"],
  audio: ["mp3", "m4a", "ogg", "wav", "flac"],
  pdf: ["pdf"],
  teks: ["txt", "md", "log", "json", "js", "jsx", "ts", "py", "sh", "c", "h", "cpp", "go", "java", "php", "conf", "cfg", "ini",
    "yml", "yaml", "toml", "csv", "xml", "html", "css", "svg", "env", "service", "timer", "list", "srt", "sql"],
};

export function jenisFile(nama) {
  const titik = nama.lastIndexOf(".");
  if (titik <= 0) return "teks";                 // tanpa ekstensi (Makefile, .bashrc): coba sebagai teks
  const e = nama.slice(titik + 1).toLowerCase();
  return Object.keys(JENIS).find(j => JENIS[j].includes(e)) || null;
}

const alamat = (path, teks) => `term/api/lihat?${new URLSearchParams(teks ? { path, teks: 1 } : { path })}`;
export const alamatLihat = alamat;

function Teks({ path }) {
  const [isi, setIsi] = useState(null);
  useEffect(() => {
    let batal = false;
    fetch(alamat(path, true)).then(async r => {
      const t = r.ok ? await r.text() : (await r.json().catch(() => ({}))).galat || "Gagal membuka file.";
      if (!batal) setIsi({ teks: t, galat: !r.ok, terpotong: r.headers.get("X-Terpotong") === "1" });
    }).catch(() => !batal && setIsi({ teks: "Koneksi terputus.", galat: true }));
    return () => { batal = true; };
  }, [path]);
  if (!isi) return <p>Memuat...</p>;
  if (isi.galat) return <p className="galat">{isi.teks}</p>;
  return (
    <>
      <pre>{isi.teks || "(file kosong)"}</pre>
      {isi.terpotong && <p className="keterangan">Hanya 200 KB pertama yang ditampilkan. Unduh untuk isi lengkap.</p>}
    </>
  );
}

// berkas: { nama, path, jenis }. onGeser(-1|1) pindah ke file sebelah.
export default function Pratinjau({ berkas, unduh, onGeser, onTutup }) {
  const [rusak, setRusak] = useState("");
  useEffect(() => setRusak(""), [berkas.path]);
  // Elemen media tidak memberi tahu sebabnya, jadi ditanyakan ke server dulu.
  const gagalPutar = async () => {
    const r = await fetch(alamat(berkas.path), { headers: { Range: "bytes=0-0" } }).catch(() => null);
    setRusak(!r ? "Koneksi ke server terputus."
      : r.status === 401 ? "Sesi login sudah berakhir. Muat ulang halaman lalu masuk lagi."
      : !r.ok ? "Server tidak bisa membuka file ini (izin, atau filenya sudah tidak ada)."
      : "Browser tidak bisa menampilkan file ini (mungkin format atau codec-nya). Unduh saja.");
  };
  useEffect(() => {
    const tekan = e => {
      if (e.key === "Escape") onTutup();
      const media = e.target.tagName === "VIDEO" || e.target.tagName === "AUDIO";   // panah di situ = maju/mundur
      if (!media && e.key === "ArrowLeft") onGeser(-1);
      if (!media && e.key === "ArrowRight") onGeser(1);
    };
    addEventListener("keydown", tekan);
    return () => removeEventListener("keydown", tekan);
  }, [onGeser, onTutup]);

  const src = alamat(berkas.path);
  return createPortal(
    <div className="pratinjau" role="dialog" aria-modal="true" aria-label={berkas.nama} onClick={e => e.target === e.currentTarget && onTutup()}>
      <div className="kotak-lihat">
        <header>
          <b>{berkas.nama}</b>
          <button type="button" aria-label="Sebelumnya" onClick={() => onGeser(-1)}>‹</button>
          <button type="button" aria-label="Berikutnya" onClick={() => onGeser(1)}>›</button>
          <a className="unduh" href={unduh} download>Unduh</a>
          <button type="button" aria-label="Tutup" onClick={onTutup}>×</button>
        </header>
        <div className="isi-lihat" key={berkas.path}>
          {rusak && <p className="galat" role="alert">{rusak}</p>}
          {!rusak && berkas.jenis === "gambar" && <img src={src} alt={berkas.nama} onError={gagalPutar} />}
          {!rusak && berkas.jenis === "video" && <video src={src} controls autoPlay playsInline onError={gagalPutar} />}
          {!rusak && berkas.jenis === "audio" && <audio src={src} controls autoPlay onError={gagalPutar} />}
          {berkas.jenis === "pdf" && <p><a className="tombol-utama" href={src} target="_blank" rel="noreferrer">Buka PDF di tab baru</a></p>}
          {berkas.jenis === "teks" && <Teks path={berkas.path} />}
        </div>
      </div>
    </div>,
    document.body,
  );
}
