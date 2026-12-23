export const NA = "N/A";
const ada = v => v !== null && v !== undefined;

export function ukuran(bita) {
  if (!ada(bita)) return NA;
  const satuan = ["B", "KB", "MB", "GB", "TB"];
  let i = 0, v = bita;
  while (v >= 1024 && i < satuan.length - 1) { v /= 1024; i += 1; }
  return `${v >= 100 || i === 0 ? Math.round(v) : v.toFixed(1)} ${satuan[i]}`;
}

export const kecepatan = mbps => (!ada(mbps) ? NA : mbps >= 1000 ? `${mbps / 1000} Gbps` : `${mbps} Mbps`);
export const nilai = (v, akhiran = "") => (ada(v) ? `${v}${akhiran}` : NA);
export const laju = kbs => (!ada(kbs) ? NA : kbs >= 1024 ? `${(kbs / 1024).toFixed(1)} MB/s` : `${kbs} KB/s`);
