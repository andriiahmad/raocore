import { useCallback, useEffect, useRef, useState } from "react";
import { Kartu, Ikon } from "./komponen.jsx";
import { panggil, FormMasuk, PerluHttps } from "./Masuk.jsx";
import { ukuran, NA } from "./format.js";
import Pratinjau, { jenisFile, alamatLihat } from "./Pratinjau.jsx";

const gabung = (dir, nama) => `${dir === "/" ? "" : dir}/${nama}`;
const tanya = (alamat, isi) => `term/api/${alamat}?${new URLSearchParams(isi)}`;

export default function HalamanBerkas({ tampil }) {
  const [tahap, setTahap] = useState("periksa");
  const [data, setData] = useState({ dir: "/", isi: [], user: "" });
  const [galat, setGalat] = useState("");
  const [antre, setAntre] = useState([]);      // daftar unggahan
  const [folder, setFolder] = useState(null);  // nama folder baru yang sedang diketik
  const [tersembunyi, setTersembunyi] = useState(false);
  const [seret, setSeret] = useState(false);
  const [formAdmin, setFormAdmin] = useState(false);
  const [buka, setBuka] = useState(null);      // file yang sedang dipratinjau
  const [sandiAdmin, setSandiAdmin] = useState("");
  const [sampaiAdmin, setSampaiAdmin] = useState(0);     // waktu habis (ms)
  const [, setDetak] = useState(0);
  const dirKini = useRef("/");
  const nomor = useRef(0);
  const kirim = useRef(new Map());             // id -> XMLHttpRequest
  const pilih = useRef(null);
  const aman = location.protocol === "https:";

  const muat = useCallback(async (dir = dirKini.current) => {
    const r = await panggil(`berkas?${new URLSearchParams({ dir })}`).catch(() => ({ kode: 0 }));
    if (r.kode === 200) {
      dirKini.current = r.dir;
      setData(r); setGalat(""); setTahap("siap");
      setSampaiAdmin(r.admin ? Date.now() + r.admin * 1000 : 0);
    } else if (r.kode === 401) setTahap("masuk");
    else { setGalat(r.galat || "Layanan file tidak menjawab."); setTahap("siap"); }
  }, []);

  useEffect(() => { if (aman && tampil) muat(); }, [aman, tampil, muat]);
  // Jangan sampai halaman ditutup diam-diam saat masih mengunggah.
  useEffect(() => {
    const cegah = e => { if (kirim.current.size) e.preventDefault(); };
    addEventListener("beforeunload", cegah);
    return () => removeEventListener("beforeunload", cegah);
  }, []);

  // Hitung mundur mode admin; begitu habis, daftar dimuat ulang dengan hak biasa.
  useEffect(() => {
    if (!sampaiAdmin) return;
    const t = setInterval(() => {
      if (Date.now() >= sampaiAdmin) { setSampaiAdmin(0); muat(); }
      else setDetak(d => d + 1);
    }, 1000);
    return () => clearInterval(t);
  }, [sampaiAdmin, muat]);

  // Pindah halaman atau folder: tutup pratinjau (video berhenti).
  useEffect(() => setBuka(null), [tampil, data.dir]);
  const bisaDilihat = data.isi.filter(x => x.biasa && jenisFile(x.nama) && (tersembunyi || !x.nama.startsWith(".")));
  const sebagai = x => ({ nama: x.nama, path: gabung(data.dir, x.nama), jenis: jenisFile(x.nama) });
  const geser = useCallback(arah => setBuka(b => {
    const i = bisaDilihat.findIndex(x => x.nama === b?.nama);
    return i < 0 ? b : sebagai(bisaDilihat[(i + arah + bisaDilihat.length) % bisaDilihat.length]);
  }), [data, tersembunyi]);  // eslint-disable-line react-hooks/exhaustive-deps
  const tutupLihat = useCallback(() => setBuka(null), []);

  if (!aman) return <PerluHttps id="berkas-aman" nama="File" tujuan="berkas" />;
  if (tahap === "periksa") return <Kartu id="berkas-periksa">Memeriksa sesi...</Kartu>;
  if (tahap === "masuk") return <FormMasuk id="berkas-masuk" nama="File" onBerhasil={() => muat("/")} />;

  const ubah = (id, isi) => setAntre(a => a.map(u => (u.id === id ? { ...u, ...isi } : u)));
  const unggah = (u, timpa) => {
    const x = new XMLHttpRequest();
    kirim.current.set(u.id, x);
    x.open("POST", tanya("unggah", { dir: u.dir, nama: u.file.name, timpa: timpa ? 1 : 0 }));
    x.setRequestHeader("Content-Type", "application/octet-stream");
    x.upload.onprogress = e => ubah(u.id, { persen: e.total ? Math.round((e.loaded / e.total) * 100) : 0 });
    x.onloadend = () => {
      kirim.current.delete(u.id);
      if (x.status === 200) { ubah(u.id, { keadaan: "selesai", persen: 100 }); muat(); }
      else if (x.status === 409) ubah(u.id, { keadaan: "ada" });
      else {
        let pesan = x.status === 0 ? "Dibatalkan atau koneksi terputus." : "Gagal mengunggah.";
        try { pesan = JSON.parse(x.responseText).galat || pesan; } catch { /* bukan JSON */ }
        ubah(u.id, { keadaan: "gagal", pesan });
      }
    };
    ubah(u.id, { keadaan: "kirim", persen: 0 });
    x.send(u.file);
  };
  const tambah = files => {
    for (const file of files) {
      const u = { id: ++nomor.current, file, dir: data.dir, persen: 0, keadaan: "ada" };
      setAntre(a => [...a, u]);
      // Nama yang sudah ada ditanyakan dulu, sebelum ada yang dikirim.
      if (!data.isi.some(x => x.nama === file.name)) unggah(u, false);
    }
  };
  const buang = id => { kirim.current.get(id)?.abort(); setAntre(a => a.filter(u => u.id !== id)); };
  const buatFolder = async e => {
    e.preventDefault();
    const r = await panggil("folder", { dir: data.dir, nama: folder.trim() });
    if (r.kode === 200) { setFolder(null); muat(); }
    else setGalat(r.galat || "Nama folder tidak sah.");
  };

  const nyalakan = async e => {
    e.preventDefault();
    const r = await panggil("admin", { sandi: sandiAdmin }).catch(() => ({ kode: 0 }));
    setSandiAdmin("");
    if (r.kode === 200) { setFormAdmin(false); muat(); }
    else if (r.kode === 401) setTahap("masuk");
    else setGalat(r.galat || "Mode admin gagal dinyalakan.");
  };
  const matikan = async () => { await panggil("admin", { mati: true }); setSampaiAdmin(0); muat(); };
  const sisa = Math.max(0, Math.round((sampaiAdmin - Date.now()) / 1000));

  const bagian = data.dir.split("/").filter(Boolean);
  const isi = data.isi.filter(x => tersembunyi || !x.nama.startsWith("."));

  return (
    <Kartu
      id="berkas" className={`${seret ? "seret" : ""} ${sampaiAdmin ? "admin" : ""}`}
      onDragOver={e => { e.preventDefault(); setSeret(true); }}
      onDragLeave={e => { if (!e.currentTarget.contains(e.relatedTarget)) setSeret(false); }}
      onDrop={e => { e.preventDefault(); setSeret(false); tambah([...e.dataTransfer.files]); }}
    >
      <h3>File</h3>
      <small>Sebagai {sampaiAdmin ? "root (mode admin)" : `akun ${data.user}`}. Seret file ke kartu ini untuk mengunggah.</small>
      {sampaiAdmin > 0 && (
        <p className="peringatan" role="status">
          <b>Mode admin aktif:</b> baca semua file. Menulis hanya ke folder milik root. Mati sendiri dalam {Math.floor(sisa / 60)}:{String(sisa % 60).padStart(2, "0")}.
          <button type="button" onClick={matikan}>Matikan sekarang</button>
        </p>
      )}
      <div className="bilah alat">
        <button type="button" className="tombol-utama" onClick={() => pilih.current.click()}>Unggah file</button>
        <input ref={pilih} type="file" multiple hidden onChange={e => { tambah([...e.target.files]); e.target.value = ""; }} />
        <button type="button" onClick={() => setFolder(folder === null ? "" : null)}>Folder baru</button>
        <button type="button" onClick={() => muat(".")}>Folder pribadi</button>
        <button type="button" onClick={() => muat("/DATA/Media")}>Media</button>
        <button type="button" aria-pressed={tersembunyi} onClick={() => setTersembunyi(!tersembunyi)}>File tersembunyi</button>
        <button type="button" onClick={() => muat()}>Muat ulang</button>
        {!sampaiAdmin && <button type="button" aria-pressed={formAdmin} onClick={() => setFormAdmin(!formAdmin)}>Mode admin</button>}
      </div>
      {formAdmin && !sampaiAdmin && (
        <form className="bilah" onSubmit={nyalakan}>
          <input type="password" value={sandiAdmin} onChange={e => setSandiAdmin(e.target.value)} autoComplete="current-password" aria-label="Kata sandi sudo" placeholder={`Ketik ulang sandi ${data.user}`} autoFocus required />
          <button type="submit" className="tombol-utama">Nyalakan 10 menit</button>
        </form>
      )}
      {folder !== null && (
        <form className="bilah" onSubmit={buatFolder}>
          <input value={folder} onChange={e => setFolder(e.target.value)} placeholder="Nama folder" aria-label="Nama folder" autoFocus required />
          <button type="submit" className="tombol-utama">Buat</button>
        </form>
      )}

      <p className="remah">
        <button type="button" onClick={() => muat("/")}>/</button>
        {bagian.map((b, i) => (
          <button type="button" key={i} onClick={() => muat(`/${bagian.slice(0, i + 1).join("/")}`)}>{b}<i>/</i></button>
        ))}
      </p>
      {galat && <p className="galat" role="alert">{galat}</p>}

      {antre.length > 0 && (
        <ul className="antre">
          {antre.map(u => (
            <li key={u.id}>
              <span>{u.file.name} <small>{ukuran(u.file.size)}</small></span>
              {u.keadaan === "kirim" && <><span className="bar"><i style={{ width: `${u.persen}%` }} /></span><small>{u.persen}%</small></>}
              {u.keadaan === "selesai" && <small className="cap ok">Selesai</small>}
              {u.keadaan === "gagal" && <small className="galat">{u.pesan}</small>}
              {u.keadaan === "ada" && <><small>Sudah ada.</small><button type="button" className="putus" onClick={() => unggah(u, true)}>Timpa</button></>}
              <button type="button" aria-label="Hapus dari daftar" onClick={() => buang(u.id)}>×</button>
            </li>
          ))}
        </ul>
      )}

      {buka && tampil && <Pratinjau berkas={buka} unduh={tanya("unduh", { path: buka.path })} onGeser={geser} onTutup={tutupLihat} />}

      <div className="gulir">
        <table>
          <thead><tr><th>Nama</th><th>Ukuran</th><th>Diubah</th><th /></tr></thead>
          <tbody>
            {isi.map(x => (
              <tr key={x.nama}>
                <td>{x.folder
                  ? <button type="button" className="nama" onClick={() => muat(gabung(data.dir, x.nama))}><Ikon nama="berkas" /> {x.nama}</button>
                  : x.biasa && jenisFile(x.nama)
                    ? <button type="button" className="nama" onClick={() => setBuka(sebagai(x))}>
                        {jenisFile(x.nama) === "gambar" ? <img className="mini" loading="lazy" alt="" src={x.ukuran < 3e6 ? alamatLihat(gabung(data.dir, x.nama)) : undefined} /> : <Ikon nama="lembar" />} {x.nama}
                      </button>
                    : <><Ikon nama="lembar" /> {x.nama}</>}{x.tautan && <small title="Tautan (symlink): menimpanya ditolak"> → {x.tautan}</small>}</td>
                <td>{x.folder ? "" : ukuran(x.ukuran)}</td>
                <td>{x.waktu ? new Date(x.waktu * 1000).toLocaleDateString("id-ID", { day: "2-digit", month: "short", year: "numeric" }) : NA}</td>
                <td>{x.biasa && <a className="unduh" href={tanya("unduh", { path: gabung(data.dir, x.nama) })} download>Unduh</a>}</td>
              </tr>
            ))}
            {isi.length === 0 && <tr><td colSpan="4">Folder kosong.</td></tr>}
          </tbody>
        </table>
      </div>
    </Kartu>
  );
}
