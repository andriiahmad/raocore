import { Suspense, lazy, useEffect, useRef, useState } from "react";
import Maskot from "./Maskot.jsx";
import { Ikon, Kartu, Statistik, Meter, GrafikArea } from "./komponen.jsx";
import { KartuProsesor, KartuKoneksi } from "./Sistem.jsx";
import { laju } from "./format.js";
import Penyimpanan from "./Penyimpanan.jsx";
import { SUASANA, TIDUR, TIDUR_SANTAI, pilih, sudahMalam, AMBANG_TRANSFER } from "./suasana.js";

// xterm hanya diunduh kalau halaman Terminal dibuka.
const HalamanTerminal = lazy(() => import("./Terminal.jsx"));
const HalamanBerkas = lazy(() => import("./Berkas.jsx"));
const HALAMAN = { storage: "Storage", berkas: "File", terminal: "Terminal" };

// Data server, diambil ulang tiap 10 detik.
function useStatus() {
  const [status, setStatus] = useState(null);
  const [putus, setPutus] = useState(false);
  useEffect(() => {
    async function muat() {
      try {
        const r = await fetch("status.json", { cache: "no-store" });
        setStatus(await r.json());
        setPutus(false);
      } catch {
        setPutus(true);
      }
    }
    muat();
    const t = setInterval(muat, 10000);
    return () => clearInterval(t);
  }, []);
  return [status, putus];
}

// CPU dan RAM dibaca tiap 2 detik; berhenti saat tab tidak dilihat.
function useCpu() {
  const [cpu, setCpu] = useState(null);
  useEffect(() => {
    async function muat() {
      if (document.hidden) return;
      try {
        const r = await fetch("cpu.json", { cache: "no-store" });
        if (r.ok) setCpu(await r.json());
      } catch { /* pil "Server tidak menjawab" sudah ditangani status.json */ }
    }
    muat();
    const t = setInterval(muat, 2000);
    return () => clearInterval(t);
  }, []);
  return cpu;
}

// Tidur setelah lama tidak diganggu. Gangguan = Rao diangkat, ada upload/download,
// atau kartu naik/turun (termasuk scroll). Gerakan mouse dan ketikan tidak membangunkannya.
const TIDUR_MS = 120000;
function useDiam() {
  const [lelap, setLelap] = useState(false);
  useEffect(() => {
    let terakhir = Date.now();
    const ganggu = () => { terakhir = Date.now(); setLelap(false); };
    addEventListener("rao-ganggu", ganggu);
    addEventListener("scroll", ganggu, { passive: true });   // hanya scroll halaman, bukan isi terminal
    const t = setInterval(() => setLelap(Date.now() - terakhir >= TIDUR_MS), 2000);
    return () => { clearInterval(t); removeEventListener("rao-ganggu", ganggu); removeEventListener("scroll", ganggu); };
  }, []);
  return lelap;
}

// #sakit, #malam, #panas, dst. di alamat untuk mencoba suasana.
function useHash() {
  const [hash, setHash] = useState(() => location.hash.slice(1));
  useEffect(() => {
    const ganti = () => setHash(location.hash.slice(1));
    addEventListener("hashchange", ganti);
    return () => removeEventListener("hashchange", ganti);
  }, []);
  return hash;
}

// Nilai kesehatan 0..100 beserta alasan pengurangannya.
export function kesehatan(s) {
  const kurang = [
    [!s.ssd_ok, 50, "SSD bermasalah"],
    [s.gagal > 0, 10 * s.gagal, `${s.gagal} service gagal`],
    [s.disk >= 80, 15, "disk hampir penuh"],
    [s.ram < 15, 15, "RAM menipis"],
    [s.suhu >= 55, 15, "SSD panas"],
    [s.update > 0, Math.min(20, Math.ceil(s.update / 10)), `${s.update} update tertunda`],
    [s.hari >= 30, 5, `${s.hari} hari tanpa reboot`],
  ].filter(k => k[0]);
  return { nilai: Math.max(0, 100 - kurang.reduce((a, k) => a + k[1], 0)), alasan: kurang.map(k => k[2]) };
}

const MENU = [["ringkasan", "Dashboard", "rumah"], ["performa", "Performa", "grafik"], ["proses", "Proses", "daftar"], ["layanan", "Service", "centang"], ["storage", "Storage", "disk"], ["berkas", "File", "berkas"], ["terminal", "Terminal", "terminal"]];

function Dashboard({ s, coba, putus, langsung }) {
  const maskot = useRef(null);
  const [rentang, setRentang] = useState("2m");
  const [rentangNet, setRentangNet] = useState("2m");
  const paksa = Object.hasOwn(SUASANA, coba);
  const mood = SUASANA[paksa ? coba : pilih(s)];
  // Sakit tetap ditampilkan walau malam, supaya masalahnya kelihatan.
  const malam = coba === "malam" || (!paksa && sudahMalam() && mood !== SUASANA.sakit);
  // Server bermasalah juga membangunkan; lonjakan beban sesaat tidak.
  const diam = useDiam();
  const beres = mood === SUASANA.senang || mood === SUASANA.ngantuk;
  const lelap = !malam && !paksa && beres && diam;
  const kalem = beres && s.beban < s.inti * 0.7;
  const tidur = malam || lelap;
  const dasar = malam ? TIDUR : lelap ? TIDUR_SANTAI : mood;
  const k = kesehatan(s);
  const transfer = Math.max(s.rx, s.tx) < AMBANG_TRANSFER ? null : s.rx >= s.tx ? "unduh" : "unggah";
  // Selama transfer berjalan, hitungan tidur diulang terus (data baru tiap 2 detik).
  useEffect(() => { if (transfer) dispatchEvent(new Event("rao-ganggu")); }, [transfer, s.rx, s.tx]);
  const datang = (id, teks) => () => maskot.current.datangi(id, teks);
  const halaman = Object.hasOwn(HALAMAN, coba) ? coba : "dashboard";
  const judul = HALAMAN[halaman] || "Dashboard";
  // Terminal tetap terpasang setelah dibuka, supaya sesinya tidak putus saat pindah halaman.
  const [pernahTerminal, setPernahTerminal] = useState(halaman === "terminal");
  useEffect(() => { if (halaman === "terminal") setPernahTerminal(true); }, [halaman]);
  // Sama untuk halaman File, supaya unggahan terus jalan saat pindah halaman.
  const [pernahBerkas, setPernahBerkas] = useState(halaman === "berkas");
  useEffect(() => { if (halaman === "berkas") setPernahBerkas(true); }, [halaman]);
  const buka = id => {
    if (HALAMAN[id]) { location.hash = id; scrollTo(0, 0); return; }
    if (halaman !== "dashboard") history.pushState(null, "", location.pathname), dispatchEvent(new HashChangeEvent("hashchange"));
    setTimeout(() => (id === "ringkasan" ? scrollTo({ top: 0, behavior: "smooth" }) : document.getElementById(id)?.scrollIntoView({ behavior: "smooth", block: "center" })), 60);
  };

  return (
    <div className="tata">
      <aside>
        <h2>◆ {s.nama}</h2>
        <nav>
          {MENU.map(([id, nama, ikon]) => (
            <button type="button" key={id} className={id === (halaman === "dashboard" ? "ringkasan" : halaman) ? "aktif" : ""} onClick={() => buka(id)}>
              <i className="kotak"><Ikon nama={ikon} /></i>{nama}
            </button>
          ))}
        </nav>
        <Kartu id="bantuan" className="bantuan">
          <b>Main sama Rao</b>
          <span>Seret untuk mengangkat, lempar, atau klik dua kali di latar supaya dia datang.</span>
        </Kartu>
      </aside>

      <main>
        <header>
          <div><small>Halaman / {judul}</small><h1>{judul}</h1></div>
          <span className={`pil ${putus ? "putus" : ""}`}>{putus ? "Server tidak menjawab" : `Diperbarui ${s.waktu}`}</span>
        </header>

        {halaman === "storage" && <Penyimpanan disks={s.disks} />}
        {pernahBerkas && (
          <div className="deret" style={{ display: halaman === "berkas" ? undefined : "none" }}>
            <Suspense fallback={<Kartu id="berkas-muat">Memuat...</Kartu>}><HalamanBerkas tampil={halaman === "berkas"} /></Suspense>
          </div>
        )}
        {pernahTerminal && (
          <div className="deret" style={{ display: halaman === "terminal" ? undefined : "none" }}>
            <Suspense fallback={<Kartu id="term-muat">Memuat terminal...</Kartu>}><HalamanTerminal /></Suspense>
          </div>
        )}
        {halaman === "dashboard" && (<>
        <div className="deret empat" id="ringkasan">
          <Statistik id="s-cpu" judul="CPU" angka={`${s.cpu}%`} kecil={`${s.inti} inti`} ikon="cpu" onKlik={datang("s-cpu", `CPU ${s.cpu}%, beban ${s.beban}.`)} />
          <Statistik id="s-ram" judul="RAM terpakai" angka={`${s.ramPakai} G`} kecil={`/ ${s.ramTotal} G`} ikon="ram" onKlik={datang("s-ram", `RAM masih tersedia ${s.ram}%.`)} />
          <Statistik id="s-disk" judul="Disk terpakai" angka={`${s.diskPakai} G`} kecil={`/ ${s.diskTotal} G`} ikon="disk" onKlik={datang("s-disk", `Disk ${s.disk}% terisi.`)} />
          <Statistik id="s-jam" judul="Menyala" angka={`${s.hari} hari`} kecil={`${s.jamNyala} jam`} ikon="jam" onKlik={datang("s-jam", `Sudah ${s.hari} hari tanpa reboot.`)} />
        </div>

        <div className="deret tengah">
          <Kartu id="sehat" onClick={datang("sehat", k.alasan.length ? `Kurangnya: ${k.alasan.join(", ")}.` : "Nilai sempurna!")}>
            <h3>Kesehatan</h3>
            <small>Dihitung dari semua metrik</small>
            <Meter nilai={k.nilai} warna={k.nilai >= 80 ? "#01b574" : k.nilai >= 50 ? "#ffb547" : "#e31a1a"} tengah={`${k.nilai}%`} bawah={k.nilai >= 80 ? "Bagus" : "Perlu dicek"} />
            <p className="catatan">{k.alasan.join(" · ") || "Tidak ada masalah"}</p>
          </Kartu>

          <Kartu id="ssd" onClick={datang("ssd", !s.ssd_ok ? "Disk ada masalah!" : s.ssd_smart === null ? "Data SMART disk tidak tersedia." : `Disk ${s.suhu ?? "N/A"} °C, sehat!`)}>
            <h3>SSD</h3>
            <small>{!s.ssd_ok ? "SMART bermasalah" : s.ssd_smart === null ? "SMART tidak tersedia" : "SMART lolos"}</small>
            <Meter nilai={(s.suhu / 70) * 100} warna={s.suhu >= 55 ? "#e31a1a" : "#2dd9fe"} tengah={s.suhu === null ? "N/A" : `${s.suhu}°`} bawah="suhu" />
            <dl>
              <div><dt>Jam menyala</dt><dd>{s.jamSsd ?? "N/A"}</dd></div>
              <div><dt>Siklus hapus</dt><dd>{s.hapus ?? "N/A"}</dd></div>
            </dl>
          </Kartu>
        </div>

        <div className="deret grafik" id="sistem">
          <KartuProsesor p={s.prosesor} />
          <KartuKoneksi j={s.jaringan} />
        </div>

        <div className="deret grafik" id="performa">
          <Kartu id="g-pakai">
            <h3>Pemakaian</h3>
            <small>CPU dan RAM, {rentang === "2m" && langsung ? "2 menit terakhir, tiap 2 detik" : "sekitar 30 menit terakhir"}</small>
            <div className="rentang">
              {[["2m", "Langsung"], ["30m", "30 menit"]].map(([k, n]) => (
                <button type="button" key={k} aria-pressed={rentang === k} onClick={() => setRentang(k)}>{n}</button>
              ))}
            </div>
            <GrafikArea riwayat={rentang === "2m" && langsung ? langsung.riwayat : s.riwayat}
              seri={[["cpu", "CPU", "#2dd9fe"], ["ram", "RAM", "#0075ff"]]} maks={100} format={v => `${v}%`} />
          </Kartu>
          <Kartu id="g-jaringan">
            <h3>Jaringan ({s.kartu})</h3>
            <small>Unduh dan unggah, {rentangNet === "2m" && langsung ? "2 menit terakhir, tiap 2 detik" : "sekitar 30 menit terakhir"}</small>
            <div className="rentang">
              {[["2m", "Langsung"], ["30m", "30 menit"]].map(([k, n]) => (
                <button type="button" key={k} aria-pressed={rentangNet === k} onClick={() => setRentangNet(k)}>{n}</button>
              ))}
            </div>
            <GrafikArea riwayat={rentangNet === "2m" && langsung ? langsung.riwayat : s.riwayat}
              seri={[["rx", "Turun", "#2dd9fe"], ["tx", "Naik", "#0075ff"]]} format={laju} />
            <dl className="empat">
              <div><dt>Diterima</dt><dd>{s.rxTotal} G</dd></div>
              <div><dt>Dikirim</dt><dd>{s.txTotal} G</dd></div>
              <div><dt>Proses</dt><dd>{s.jumlahProses}</dd></div>
              <div><dt>Update</dt><dd>{s.update}</dd></div>
            </dl>
          </Kartu>
        </div>

        <div className="deret bawah">
          <Kartu id="proses">
            <h3>Proses</h3>
            <small>Pemakai RAM terbesar</small>
            <table>
              <thead><tr><th>Nama</th><th>RAM</th><th>CPU</th><th /></tr></thead>
              <tbody>
                {s.proses.map((p, i) => (
                  <tr key={i}>
                    <td>{p.nama}</td><td>{p.ram} MB</td><td>{p.cpu}%</td>
                    <td><span className="bar"><i style={{ width: `${(p.ram / Math.max(1, s.proses[0].ram)) * 100}%` }} /></span></td>
                  </tr>
                ))}
              </tbody>
            </table>
          </Kartu>
          <Kartu id="layanan">
            <h3>Service</h3>
            <small>{s.layanan.filter(l => l.aktif).length} dari {s.layanan.length} aktif</small>
            <ul>
              {s.layanan.map(l => (
                <li key={l.nama} className={l.aktif ? "hidup" : "mati"}>{l.nama}<span>{l.aktif ? "aktif" : "mati"}</span></li>
              ))}
            </ul>
          </Kartu>
        </div>
        </>)}
      </main>

      <Maskot ref={maskot} s={s} dasar={dasar} tidur={tidur} kalem={kalem} transfer={transfer} tenang={halaman === "terminal" || halaman === "berkas"} />
    </div>
  );
}

export default function App() {
  const [status, putus] = useStatus();
  const langsung = useCpu();
  const coba = useHash();
  // Angka 2 detik menimpa angka CPU/RAM yang lebih lama.
  const s = status && langsung ? { ...status, cpu: langsung.cpu, beban: langsung.beban, ram: langsung.ram, rx: langsung.rx, tx: langsung.tx, ramPakai: langsung.ramPakai, prosesor: langsung.prosesor } : status;
  if (!s?.disks) return <p className="memuat">{putus ? "Server tidak menjawab." : "Memanggil Rao..."}</p>;
  return <Dashboard s={s} coba={coba} putus={putus} langsung={langsung} />;
}
