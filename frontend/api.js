async function api(method, path, body, token) {
  const headers = {};
  if (body) headers["Content-Type"] = "application/json";
  if (token) headers["Authorization"] = "Bearer " + token;

  const res = await fetch(path, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  });
  const data = await res.json().catch(() => ({}));

  if (!res.ok) {
    const fields = (data.details || [])
      .flatMap((d) => d.field_violations || [])
      .map((v) => `${v.field}: ${v.description}`)
      .join(", ");
    throw new Error(fields || data.message || data.error || "Request failed: " + res.status);
  }
  return data;
}

function show(text, ok) {
  const el = document.getElementById("msg");
  el.textContent = text;
  el.className = ok ? "ok" : "error";
}