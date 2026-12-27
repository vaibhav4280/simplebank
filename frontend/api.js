
async function api(method, path, body, token) {
  const headers = {};

  if (body) {
    headers["Content-Type"] = "application/json";
  }

  if (token) {
    headers["Authorization"] = "Bearer " + token;
  }

  let response;

  try {
    response = await fetch(path, {
      method,
      headers,
      body: body ? JSON.stringify(body) : undefined,
    });
  } catch {
    throw new Error("Unable to connect to SimpleBank. Check your network connection.");
  }

  const data = await response.json().catch(() => ({}));

  if (!response.ok) {
    const fields = (data.details || [])
      .flatMap((detail) => detail.field_violations || [])
      .map((violation) =>
        `${violation.field}: ${violation.description}`
      )
      .join(", ");

    throw new Error(
      fields ||
      data.message ||
      data.error ||
      "Request failed: " + response.status
    );
  }

  return data;
}

let messageTimer;

function show(message, success = true) {
  const element = document.getElementById("msg");

  if (!element) return;

  element.textContent = message;
  element.className = success ? "toast ok" : "toast error";

  clearTimeout(messageTimer);

  messageTimer = setTimeout(() => {
    element.className = "toast";
    element.textContent = "";
  }, 5000);
}
