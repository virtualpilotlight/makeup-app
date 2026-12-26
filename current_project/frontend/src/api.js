// All requests go to /api on the same address as the page.
export async function api(path, { method = "GET", json, form } = {}) {
  const headers = { "X-Makeup-App": "1" };
  if (json) headers["Content-Type"] = "application/json";
  const res = await fetch(`/api${path}`, {
    method,
    headers,
    body: json ? JSON.stringify(json) : form,
  });
  if (!res.ok) {
    const error = new Error((await res.text()) || `server said ${res.status}`);
    error.status = res.status;
    throw error;
  }
  if (res.status === 204) return null;
  const text = await res.text();
  return text ? JSON.parse(text) : null;
}
