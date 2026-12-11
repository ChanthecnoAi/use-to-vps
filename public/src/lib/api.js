// Semua request ke backend lewat sini: menambah header anti-CSRF dan
// memberi tahu aplikasi saat sesi login habis.
export async function apiFetch(url, options = {}) {
  const headers = new Headers(options.headers);
  headers.set("X-Requested-With", "use-to-vps");

  if (options.body && !headers.has("Content-Type")) {
    headers.set("Content-Type", "application/json");
  }

  const response = await fetch(url, {
    ...options,
    headers,
    credentials: "same-origin",
  });

  if (response.status === 401 && url !== "/api/login") {
    window.dispatchEvent(new Event("uvps:unauthorized"));
  }

  return response;
}

// Ambil pesan error dari respons ({"error": "..."}) atau pakai teks cadangan.
export async function readError(response, fallback) {
  try {
    const data = await response.json();
    return data.error || fallback;
  } catch {
    return fallback;
  }
}
