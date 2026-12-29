(function () {
  const BASE_URL = window.location.protocol === "file:" ? "http://localhost:8080" : window.location.origin;
  const TOKEN_KEY = "absen_pkl_token";

  async function request(path, options) {
    const config = options || {};
    const headers = new Headers(config.headers || {});
    const token = localStorage.getItem(TOKEN_KEY);

    if (token) headers.set("Authorization", `Bearer ${token}`);
    if (config.body && !(config.body instanceof FormData)) {
      headers.set("Content-Type", "application/json");
    }

    let response;
    try {
      response = await fetch(`${BASE_URL}${path}`, { ...config, headers });
    } catch (error) {
      throw new Error("Tidak dapat terhubung ke server. Pastikan backend berjalan di localhost:8080.");
    }

    let payload = null;
    const contentType = response.headers.get("content-type") || "";
    if (contentType.includes("application/json")) {
      payload = await response.json();
    }

    if (!response.ok) {
      const error = new Error(payload?.pesan || "Permintaan gagal. Silakan coba lagi.");
      error.status = response.status;
      error.payload = payload;
      throw error;
    }
    return payload;
  }

  window.AbsenAPI = {
    BASE_URL,
    TOKEN_KEY,
    request,
    json(path, method, data) {
      return request(path, {
        method,
        body: data === undefined ? undefined : JSON.stringify(data),
      });
    },
  };
})();
