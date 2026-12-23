import { Kartu, Meter } from "./komponen.jsx";
import { NA, ukuran, nilai, laju } from "./format.js";

function Disk({ d }) {
  const dipakai = d.terpakai !== null ? d.terpakai + d.tersedia : 0;
  const persen = dipakai ? Math.round((d.terpakai / dipakai) * 100) : null;
  return (
    <Kartu id={`disk-${d.nama}`}>
      <div className="kepala-disk">
        <div>
          <h3>{d.model || "Model tidak diketahui"}</h3>
          <small>/dev/{d.nama} · {d.jenis}{d.antarmuka ? ` · ${d.antarmuka.toUpperCase()}` : ""}</small>
        </div>
        <span className={`cap ${d.smart === "Sehat" ? "ok" : d.smart ? "gagal" : "tidak"}`}>SMART {d.smart || NA}</span>
      </div>

      <div className="isi-disk">
        <Meter nilai={persen ?? 0} warna={persen >= 85 ? "#e31a1a" : "#0075ff"} tengah={persen === null ? NA : `${persen}%`} bawah="terisi" />
        <dl>
          <div><dt>Kapasitas total</dt><dd>{ukuran(d.total)}</dd></div>
          <div><dt>Terpakai</dt><dd>{ukuran(d.terpakai)}</dd></div>
          <div><dt>Tersedia</dt><dd>{ukuran(d.tersedia)}</dd></div>
          <div><dt>Suhu</dt><dd>{nilai(d.suhu, " °C")}</dd></div>
          <div><dt>Kesehatan SSD</dt><dd>{nilai(d.sisaUmur, "%")}</dd></div>
          <div><dt>Jam operasional</dt><dd>{nilai(d.jam, " jam")}</dd></div>
          <div><dt>Baca</dt><dd>{laju(d.bacaKBs)}</dd></div>
          <div><dt>Tulis</dt><dd>{laju(d.tulisKBs)}</dd></div>
        </dl>
      </div>
      <p className="keterangan">
        Sejak boot: dibaca {ukuran(d.bacaTotal)}, ditulis {ukuran(d.tulisTotal)}.
        {d.sektorDiganti !== null && ` Sektor diganti: ${d.sektorDiganti}.`}
        {" "}Terpakai dan tersedia hanya dihitung dari partisi yang terpasang.
      </p>

      <div className="gulir">
        <table>
          <thead><tr><th>Partisi</th><th>Filesystem</th><th>Mount point</th><th>Ukuran</th><th>Terpakai</th><th>Tersedia</th></tr></thead>
          <tbody>
            {d.partisi.map(p => (
              <tr key={p.nama}>
                <td>{p.nama}</td><td>{p.fs || NA}</td><td>{p.mount.join(", ") || "tidak terpasang"}</td>
                <td>{ukuran(p.ukuran)}</td><td>{ukuran(p.terpakai)}</td><td>{ukuran(p.tersedia)}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </Kartu>
  );
}

export default function Penyimpanan({ disks }) {
  if (!disks.length) return <Kartu id="disk-kosong"><h3>Tidak ada disk terdeteksi</h3></Kartu>;
  return <div className="deret">{disks.map(d => <Disk key={d.nama} d={d} />)}</div>;
}
