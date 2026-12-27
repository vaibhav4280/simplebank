
const $ = (id) => document.getElementById(id);

let session = null;

try {
  session = JSON.parse(sessionStorage.getItem("session"));
} catch {
  sessionStorage.removeItem("session");
}

function render() {
  $("guest").hidden = !!session;
  $("profile").hidden = !session;

  if (!session) return;

  const user = session.user;

  $("who").value = user.username || "";
  $("welcome-name").textContent =
    (user.full_name || user.username || "there").split(" ")[0];

  $("avatar").textContent =
    (user.full_name || user.username || "S").charAt(0).toUpperCase();

  $("update").full_name.value = user.full_name || "";
  $("update").email.value = user.email || "";
  $("update").password.value = "";

  $("today").textContent = new Date().toLocaleDateString("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    year: "numeric",
  });
}

function save(next) {
  session = next;

  if (next) {
    sessionStorage.setItem("session", JSON.stringify(next));
  } else {
    sessionStorage.removeItem("session");
  }

  render();

  // Refresh banking data after login/logout.
  document.dispatchEvent(new Event("session"));
}

function onSubmit(id, handler) {
  $(id).addEventListener("submit", async (event) => {
    event.preventDefault();

    const form = event.target;
    const button = form.querySelector('button[type="submit"]') || form.querySelector("button");

    if (button.disabled) return;

    button.disabled = true;

    const originalText = button.textContent;
    button.textContent = "Please wait...";

    try {
      await handler(Object.fromEntries(new FormData(form)), form);
    } catch (error) {
      show(error.message || "Something went wrong.", false);
    } finally {
      button.disabled = false;
      button.textContent = originalText;
    }
  });
}

// Authentication tabs.
document.querySelectorAll("[data-auth]").forEach((tab) => {
  tab.addEventListener("click", () => {
    const type = tab.dataset.auth;

    document.querySelectorAll("[data-auth]").forEach((item) => {
      item.classList.toggle("active", item === tab);
    });

    $("login").hidden = type !== "login";
    $("register").hidden = type !== "register";
  });
});

// Registration.
onSubmit("register", async (data, form) => {
  await api("POST", "/v1/create_user", data);

  form.reset();

  document.querySelector('[data-auth="login"]').click();

  show("Registration successful. Check your email for verification.", true);
});

// Login.
onSubmit("login", async (data, form) => {
  const response = await api("POST", "/v1/login_user", data);

  if (!response.access_token || !response.user) {
    throw new Error("Invalid login response from server.");
  }

  save({
    token: response.access_token,
    user: response.user,
  });

  form.reset();

  show("Welcome back. You are successfully logged in.", true);
});

// Update profile.
onSubmit("update", async (data) => {
  const body = {
    username: session.user.username,
  };

  if (data.full_name && data.full_name !== session.user.full_name) {
    body.full_name = data.full_name;
  }

  if (data.email && data.email !== session.user.email) {
    body.email = data.email;
  }

  if (data.password) {
    body.password = data.password;
  }

  if (Object.keys(body).length === 1) {
    show("No profile changes to save.", true);
    return;
  }

  const response = await api(
    "PATCH",
    "/v1/update_user",
    body,
    session.token
  );

  save({
    token: session.token,
    user: response.user,
  });

  show("Your profile has been updated.", true);
});

// Logout.
$("logout").addEventListener("click", () => {
  save(null);
  show("You have been signed out.", true);
});

// Navigation active state.
document.querySelectorAll(".nav-link").forEach((link) => {
  link.addEventListener("click", () => {
    document.querySelectorAll(".nav-link").forEach((item) => {
      item.classList.remove("active");
    });

    link.classList.add("active");
  });
});

render();

document.dispatchEvent(new Event("session"));
