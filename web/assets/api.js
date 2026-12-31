(function () {
  const BASE_URL = window.location.protocol === "file:" ? "http://localhost:8080" : window.location.origin;
  const TOKEN_KEY = "absen_pkl_token";

  async function request(path, options) {
    const config = options || {};
    const headers = new Headers(config.headers || {});
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) headers.set("Authorization", `Bearer ${token}`);
    if (config.body && !(config.body instanceof FormData)) headers.set("Content-Type", "application/json");

    let response;
    try {
      response = await fetch(`${BASE_URL}${path}`, { ...config, headers });
    } catch {
      throw new Error("Tidak dapat terhubung ke server. Pastikan backend berjalan.");
    }

    let payload = null;
    if ((response.headers.get("content-type") || "").includes("application/json")) {
      payload = await response.json();
    }
    if (!response.ok) {
      const error = new Error(payload?.pesan || "Permintaan gagal.");
      error.status = response.status;
      error.payload = payload;
      throw error;
    }
    return payload;
  }

  async function download(path) {
    const headers = new Headers();
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) headers.set("Authorization", `Bearer ${token}`);
    const response = await fetch(`${BASE_URL}${path}`, { headers });
    if (!response.ok) {
      let payload = null;
      try { payload = await response.json(); } catch {}
      throw new Error(payload?.pesan || "Gagal mengunduh Excel.");
    }
    const blob = await response.blob();
    const disposition = response.headers.get("content-disposition") || "";
    const match = disposition.match(/filename\*=UTF-8''([^;]+)|filename="?([^";]+)"?/i);
    let filename = decodeURIComponent(match?.[1] || match?.[2] || "laporan-absensi.xlsx");
    filename = filename.replace(/[\\/:*?"<>|]/g, "_");
    const url = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = url;
    anchor.download = filename;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }

  window.AbsenAPI = { BASE_URL, TOKEN_KEY, request, download, json(path, method, data) {
    return request(path, { method, body: data === undefined ? undefined : JSON.stringify(data) });
  }};
})();
