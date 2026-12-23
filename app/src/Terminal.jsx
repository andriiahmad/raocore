import { useCallback, useEffect, useRef, useState } from "react";
import { Terminal } from "@xterm/xterm";
import { FitAddon } from "@xterm/addon-fit";
import "@xterm/xterm/css/xterm.css";
import { Kartu } from "./komponen.jsx";
import { panggil, FormMasuk, PerluHttps } from "./Masuk.jsx";

const ALASAN = {
  selesai: "shell ditutup", diputus: "diputus dari daftar sesi", logout: "keluar", kedaluwarsa: "login kedaluwarsa",
  diam_terlalu_lama: "terlalu lama tanpa ketikan", terlalu_banyak_sesi: "batas jumlah sesi tercapai",
  pengguna_ditolak: "akun tidak diizinkan", koneksi_induk_hilang: "koneksi SSH terputus, masuk lagi", sesi_berakhir: "login berakhir", gagal_membuka: "server gagal membuka sesi",
};

function Layar({ aktif, onSelesai }) {
  const wadah = useRef(null);
  const pas = useRef(null);

  useEffect(() => {
    const term = new Terminal({
      cursorBlink: true, fontSize: 13, scrollback: 3000,
      fontFamily: 'ui-monospace, "JetBrains Mono", "DejaVu Sans Mono", Menlo, Consolas, monospace',
      theme: { background: "#050922", foreground: "#e6edf7", cursor: "#2dd9fe", selectionBackground: "#0075ff66" },
    });
    const fit = new FitAddon();
    term.loadAddon(fit);
    term.open(wadah.current);
    fit.fit();
    const ws = new WebSocket(`wss://${location.host}/term/ws?kolom=${term.cols}&baris=${term.rows}`);
    ws.binaryType = "arraybuffer";
    const kirim = d => ws.readyState === WebSocket.OPEN && ws.send(JSON.stringify(d));
    ws.onmessage = e => term.write(new Uint8Array(e.data));
    let dibuang = false;
    ws.onclose = e => {
      if (dibuang) return;
      term.write(`\r\n\x1b[33m[sesi berakhir: ${ALASAN[e.reason] || e.reason || "koneksi terputus"}]\x1b[0m\r\n`);
      onSelesai();
    };
    term.onData(d => kirim({ t: "k", d }));
    term.onResize(({ cols, rows }) => kirim({ t: "u", kolom: cols, baris: rows }));
    // Ikuti perubahan ukuran jendela; lewati saat halaman disembunyikan.
    let tampak = true;
    const pasang = () => {
      const kini = !!wadah.current?.offsetParent;
      if (kini) fit.fit();
      if (kini && !tampak) term.focus();   // kembali dari halaman lain: ketikan langsung masuk
      tampak = kini;
    };
    const pengamat = new ResizeObserver(pasang);
    pengamat.observe(wadah.current);
    pas.current = () => { pasang(); term.focus(); };
    term.focus();
    return () => { dibuang = true; pengamat.disconnect(); ws.close(); term.dispose(); };
  }, []);  // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => { if (aktif) pas.current?.(); }, [aktif]);
  return <div className="layar" ref={wadah} style={{ display: aktif ? "block" : "none" }} />;
}

export default function HalamanTerminal() {
  const [tahap, setTahap] = useState("periksa");
  const [info, setInfo] = useState({ user: "", sesi: [] });
  const [tab, setTab] = useState([]);
  const [aktif, setAktif] = useState(null);
  const nomor = useRef(0);
  const aman = location.protocol === "https:";

  const muat = useCallback(async () => {
    const r = await panggil("saya");
    if (r.kode === 200) {
      setInfo(r);
      setTahap("siap");
    } else if (r.kode === 401) {
      setTahap("masuk");
      setTab([]);
    } else {
      setTahap("galat");
    }
  }, []);

  useEffect(() => {
    if (!aman) return;
    muat().catch(() => setTahap("galat"));
    const t = setInterval(() => muat().catch(() => {}), 8000);
    return () => clearInterval(t);
  }, [aman, muat]);

  if (!aman) return <PerluHttps id="term-aman" nama="Terminal" tujuan="terminal" />;
  if (tahap === "periksa") return <Kartu id="term-periksa">Memeriksa sesi...</Kartu>;
  if (tahap === "galat") return <Kartu id="term-galat"><h3>Layanan terminal tidak menjawab</h3><p className="keterangan">Periksa: systemctl status shirao-terminal</p></Kartu>;

  if (tahap === "masuk") return <FormMasuk id="term-masuk" nama="Terminal" onBerhasil={muat} />;

  const baru = () => {
    const kunci = ++nomor.current;
    setTab(t => [...t, { kunci, user: info.user, mati: false }]);
    setAktif(kunci);
  };
  const tutup = kunci => {
    setTab(t => {
      const sisa = t.filter(x => x.kunci !== kunci);
      if (kunci === aktif) setAktif(sisa.at(-1)?.kunci ?? null);
      return sisa;
    });
    setTimeout(muat, 500);
  };
  const keluar = async () => { await panggil("keluar", {}); setTab([]); setTahap("masuk"); };

  return (
    <>
      <Kartu id="term" className="term">
        <div className="bilah">
          <b>{info.user}</b>
          <button type="button" className="tombol-utama" onClick={baru} disabled={info.penuh}>+ Sesi baru</button>
          {tab.map(t => (
            <span key={t.kunci} className={`tab ${t.kunci === aktif ? "aktif" : ""} ${t.mati ? "mati" : ""}`}>
              <button type="button" onClick={() => setAktif(t.kunci)}>{t.user} #{t.kunci}</button>
              <button type="button" aria-label={`Tutup sesi ${t.kunci}`} onClick={() => tutup(t.kunci)}>×</button>
            </span>
          ))}
          <button type="button" className="keluar" onClick={keluar}>Keluar</button>
        </div>
        {tab.length === 0 && <p className="keterangan">Belum ada sesi. Tekan “+ Sesi baru”.</p>}
        {tab.map(t => (
          <Layar key={t.kunci} aktif={t.kunci === aktif}
            onSelesai={() => { setTab(d => d.map(x => (x.kunci === t.kunci ? { ...x, mati: true } : x))); setTimeout(muat, 500); }} />
        ))}
      </Kartu>
      <Kartu id="term-sesi">
        <h3>Sesi aktif di server</h3>
        <small>Maksimal {info.maks}. Aktivitas dicatat di /var/log/shirao-terminal.</small>
        <div className="gulir">
          <table>
            <thead><tr><th>Akun</th><th>Dari</th><th>Sejak</th><th /></tr></thead>
            <tbody>
              {info.sesi.map(s => (
                <tr key={s.id}>
                  <td>{s.user}{s.milik ? " (kamu)" : ""}</td><td>{s.ip}</td>
                  <td>{new Date(s.sejak * 1000).toLocaleTimeString("id-ID")}</td>
                  <td><button type="button" className="putus" onClick={async () => { await panggil("tutup", { id: s.id }); muat(); }}>Putus</button></td>
                </tr>
              ))}
              {info.sesi.length === 0 && <tr><td colSpan="4">Tidak ada sesi.</td></tr>}
            </tbody>
          </table>
        </div>
      </Kartu>
    </>
  );
}
