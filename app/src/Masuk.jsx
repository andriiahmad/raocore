import { useState } from "react";
import { Kartu } from "./komponen.jsx";

export async function panggil(alamat, data) {
  const r = await fetch(`term/api/${alamat}`, data && { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(data) });
  const isi = await r.json().catch(() => ({}));
  return { kode: r.status, ...isi };
}

export function PerluHttps({ id, nama, tujuan }) {
  return (
    <Kartu id={id}>
      <h3>{nama} hanya lewat HTTPS</h3>
      <p className="keterangan">Supaya kata sandi tidak terkirim polos di jaringan, buka versi aman. Sertifikatnya dibuat server sendiri, jadi browser akan memberi peringatan sekali.</p>
      <p><a className="tombol-utama" href={`https://${location.hostname}:8766/#${tujuan}`}>Buka versi aman</a></p>
    </Kartu>
  );
}

export function FormMasuk({ id, nama, onBerhasil }) {
  const [user, setUser] = useState("");
  const [sandi, setSandi] = useState("");
  const [galat, setGalat] = useState("");
  return (
    <Kartu id={id} className="kotak-masuk">
      <h3>Masuk ke {nama}</h3>
      <small>Pakai nama akun dan kata sandi Linux di server ini.</small>
      <form
        onSubmit={async e => {
          e.preventDefault();
          setGalat("");
          const r = await panggil("masuk", { user, sandi }).catch(() => ({ kode: 0 }));
          setSandi("");
          if (r.kode === 200) onBerhasil();
          else setGalat(r.galat || "Tidak bisa menghubungi server.");
        }}
      >
        <input value={user} onChange={e => setUser(e.target.value.trim())} autoComplete="username" autoCapitalize="none" spellCheck="false" aria-label="Nama akun" placeholder="Nama akun" required />
        <input type="password" value={sandi} onChange={e => setSandi(e.target.value)} autoComplete="current-password" aria-label="Kata sandi" placeholder="Kata sandi" required />
        <button type="submit" className="tombol-utama">Masuk</button>
      </form>
      {galat && <p className="galat" role="alert">{galat}</p>}
    </Kartu>
  );
}
