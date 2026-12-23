import { Kartu } from "./komponen.jsx";
import { NA, kecepatan, nilai } from "./format.js";

const DAYA = {
  terukur: ["ok", "Terukur", "Dibaca dari sensor energi CPU (RAPL). Hanya paket CPU, bukan seluruh server."],
  estimasi: ["kira", "Estimasi CPU", "RAPL pada prosesor ini dihitung dari model internal, bukan pengukuran fisik. Hanya paket CPU."],
};

export function KartuProsesor({ p }) {
  const daya = DAYA[p.jenisWatt];
  return (
    <Kartu id="prosesor">
      <h3>Prosesor</h3>
      <small>{p.model || NA}</small>
      <dl className="empat">
        <div><dt>Core fisik</dt><dd>{nilai(p.intiFisik)}</dd></div>
        <div><dt>Thread</dt><dd>{nilai(p.thread)}</dd></div>
        <div><dt>Frekuensi</dt><dd>{p.mhz ? `${(p.mhz / 1000).toFixed(2)} GHz` : NA}</dd></div>
        <div><dt>Daya CPU</dt><dd>{nilai(p.watt, " W")}</dd></div>
      </dl>
      {p.perThread.length > 0 && (
        <p className="keping">{p.perThread.map((m, i) => <span key={i}>T{i} <b>{(m / 1000).toFixed(2)}</b></span>)}</p>
      )}
      <p className="keterangan">
        <span className={`cap ${daya ? daya[0] : "tidak"}`}>{daya ? daya[1] : "Tidak tersedia"}</span>
        {daya ? daya[2] : "Sensor daya tidak ada pada perangkat ini."}
        {p.mhzMin && p.mhzMaks ? ` Rentang frekuensi ${p.mhzMin / 1000}–${p.mhzMaks / 1000} GHz.` : ""}
      </p>
    </Kartu>
  );
}

export function KartuKoneksi({ j }) {
  const sambung = j.status === "Terhubung";
  return (
    <Kartu id="koneksi">
      <h3>Koneksi Jaringan</h3>
      <small>{j.antarmuka ? `Antarmuka ${j.antarmuka}` : "Antarmuka tidak terdeteksi"}</small>
      <p className="angka-besar">
        {kecepatan(j.mbps)}
        <span className={`cap ${sambung ? "ok" : "gagal"}`}>{j.status}</span>
      </p>
      <dl>
        <div><dt>IPv4 lokal</dt><dd>{j.ipv4.length ? j.ipv4.map(a => `${a.ip}/${a.prefix}`).join(", ") : NA}</dd></div>
        <div><dt>Gateway</dt><dd>{j.gateway || NA}</dd></div>
        <div><dt>Duplex</dt><dd>{j.duplex || NA}</dd></div>
        <div><dt>Jenis</dt><dd>{j.nirkabel ? "Nirkabel" : "Kabel"}</dd></div>
      </dl>
    </Kartu>
  );
}
