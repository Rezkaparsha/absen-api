(function () {
  const BASE_URL = window.location.protocol === "file:"
    ? "http://localhost:8080"
    : window.location.origin;
  const TOKEN_KEY = "absen_pkl_token";

  function authHeaders(existing) {
    const headers = new Headers(existing || {});
    const token = localStorage.getItem(TOKEN_KEY);
    if (token) headers.set("Authorization", `Bearer ${token}`);
    return headers;
  }

  async function readError(response, fallback) {
    let payload = null;
    try {
      if ((response.headers.get("content-type") || "").includes("application/json")) {
        payload = await response.json();
      }
    } catch {
      payload = null;
    }
    const error = new Error(payload?.pesan || fallback);
    error.status = response.status;
    error.payload = payload;
    return error;
  }

  async function request(path, options) {
    const config = options || {};
    const headers = authHeaders(config.headers);
    if (config.body && !(config.body instanceof FormData)) {
      headers.set("Content-Type", "application/json");
    }

    let response;
    try {
      response = await fetch(`${BASE_URL}${path}`, { ...config, headers });
    } catch {
      throw new Error("Tidak dapat terhubung ke server. Pastikan backend berjalan.");
    }

    if (!response.ok) throw await readError(response, "Permintaan gagal.");
    if ((response.headers.get("content-type") || "").includes("application/json")) {
      return response.json();
    }
    return null;
  }

  async function download(path) {
    let response;
    try {
      response = await fetch(`${BASE_URL}${path}`, { headers: authHeaders() });
    } catch {
      throw new Error("Tidak dapat terhubung ke server. Periksa koneksi lalu coba lagi.");
    }
    if (!response.ok) throw await readError(response, "Gagal mengunduh laporan Excel.");

    const blob = await response.blob();
    const disposition = response.headers.get("content-disposition") || "";
    const match = disposition.match(/filename\*=UTF-8''([^;]+)|filename="?([^";]+)"?/i);
    let filename = match?.[1] || match?.[2] || "laporan-absensi.xlsx";
    try {
      filename = decodeURIComponent(filename);
    } catch {
      filename = "laporan-absensi.xlsx";
    }
    filename = filename.replace(/[\\/:*?"<>|]/g, "_");
    if (!filename.toLowerCase().endsWith(".xlsx")) filename += ".xlsx";

    const objectUrl = URL.createObjectURL(blob);
    const anchor = document.createElement("a");
    anchor.href = objectUrl;
    anchor.download = filename;
    document.body.appendChild(anchor);
    anchor.click();
    anchor.remove();
    window.setTimeout(() => URL.revokeObjectURL(objectUrl), 1000);
  }

  window.AbsenAPI = {
    BASE_URL,
    TOKEN_KEY,
    request,
    download,
    json(path, method, data) {
      return request(path, {
        method,
        body: data === undefined ? undefined : JSON.stringify(data),
      });
    },
  };
})();
