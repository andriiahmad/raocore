import { useState } from "react";

const IKON = {
  cpu: "M9 3v3M15 3v3M9 18v3M15 18v3M3 9h3M3 15h3M18 9h3M18 15h3M6 6h12v12H6zM10 10h4v4h-4z",
  ram: "M3 8h18v8H3zM7 16v3M12 16v3M17 16v3M7 11h2M11 11h2M15 11h2",
  disk: "M4 6c0-4 16-4 16 0s-16 4-16 0zm0 0v12c0 4 16 4 16 0V6M4 12c0 4 16 4 16 0",
  jam: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM12 7v5l4 2",
  rumah: "M3 11l9-8 9 8v10h-6v-6H9v6H3z",
  grafik: "M4 20V10M10 20V4M16 20v-7M22 20H2",
  daftar: "M8 6h13M8 12h13M8 18h13M3 6h1M3 12h1M3 18h1",
  terminal: "M3 4h18v16H3zM7 9l3 3-3 3M13 15h4",
  berkas: "M3 6h6l2 2h10v11H3z",
  lembar: "M6 3h8l4 4v14H6zM14 3v4h4",
  centang: "M12 3a9 9 0 1 0 0 18 9 9 0 0 0 0-18zM8 12l3 3 5-6",
};

export function Ikon({ nama }) {
  return (
    <svg className="ikon" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" strokeLinejoin="round" aria-hidden="true">
      <path d={IKON[nama]} />
    </svg>
  );
}

export function Kartu({ id, className = "", children, ...lain }) {
  return <section id={id} data-pijak={id} className={`kartu ${className}`} {...lain}>{children}</section>;
}

export function Statistik({ id, judul, angka, kecil, ikon, onKlik }) {
  return (
    <Kartu id={id} className="statistik" onClick={onKlik}>
      <div><span>{judul}</span><b>{angka} <small>{kecil}</small></b></div>
      <i className="kotak"><Ikon nama={ikon} /></i>
    </Kartu>
  );
}

// Busur 270 derajat, nilai 0..100.
export function Meter({ nilai, warna = "#0075ff", tengah, bawah }) {
  const r = 52, keliling = 2 * Math.PI * r, busur = keliling * 0.75;
  return (
    <div className="meter">
      <svg viewBox="0 0 130 130">
        <g transform="rotate(135 65 65)" fill="none" strokeWidth="10" strokeLinecap="round">
          <circle cx="65" cy="65" r={r} stroke="#ffffff14" strokeDasharray={`${busur} ${keliling}`} />
          <circle className="isi" cx="65" cy="65" r={r} stroke={warna} strokeDasharray={`${(busur * Math.max(0, Math.min(100, nilai))) / 100} ${keliling}`} />
        </g>
      </svg>
      <div><b>{tengah}</b><span>{bawah}</span></div>
    </div>
  );
}

function garis(nilai, maks) {
  const n = nilai.length;
  const t = nilai.map((v, i) => [n > 1 ? (i / (n - 1)) * 600 : 600, 196 - (Math.min(v, maks) / maks) * 184]);
  if (n === 1) t.unshift([0, t[0][1]]);
  return t.reduce((d, [x, y], i) => {
    if (!i) return `M${x} ${y}`;
    const [px, py] = t[i - 1], tengah = (px + x) / 2;
    return `${d}C${tengah} ${py} ${tengah} ${y} ${x} ${y}`;
  }, "");
}

// seri: [kunci, nama, warna]. Tanpa "maks", skalanya mengikuti nilai tertinggi.
export function GrafikArea({ riwayat, seri, maks, format }) {
  const [i, setI] = useState(null);
  const pilih = riwayat[i ?? riwayat.length - 1];
  const atas = maks ?? Math.max(10, ...riwayat.flatMap(r => seri.map(([k]) => r[k]))) * 1.1;
  return (
    <>
      <p className="legenda">
        {seri.map(([k, nama, w]) => <span key={k} style={{ "--w": w }}>{nama} {pilih && format(pilih[k])}</span>)}
        <em>{pilih?.jam}</em>
      </p>
      <div
        className="area"
        onPointerMove={e => {
          const r = e.currentTarget.getBoundingClientRect();
          setI(Math.max(0, Math.min(riwayat.length - 1, Math.round(((e.clientX - r.left) / r.width) * (riwayat.length - 1)))));
        }}
        onPointerLeave={() => setI(null)}
      >
        <svg viewBox="0 0 600 200" preserveAspectRatio="none">
          {[12, 58, 104, 150, 196].map(y => <line key={y} x1="0" x2="600" y1={y} y2={y} className="kisi" />)}
          {seri.map(([k, , w]) => {
            const d = garis(riwayat.map(r => r[k]), atas);
            return (
              <g key={k}>
                <path d={`${d}L600 200L0 200Z`} fill={w} opacity=".18" />
                <path d={d} fill="none" stroke={w} strokeWidth="3" vectorEffect="non-scaling-stroke" />
              </g>
            );
          })}
          {i !== null && riwayat.length > 1 && <line x1={(i / (riwayat.length - 1)) * 600} x2={(i / (riwayat.length - 1)) * 600} y1="0" y2="200" className="penunjuk" />}
        </svg>
        {!maks && <span className="puncak">{format(Math.round(atas))}</span>}
      </div>
    </>
  );
}
