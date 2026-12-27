
const $ = (id) => document.getElementById(id);

let session = null;
let currentPage = "overview";

try {
  session = JSON.parse(sessionStorage.getItem("session"));
} catch {
  sessionStorage.removeItem("session");
}

const pageTitles = {
  overview: "Overview",
  accounts: "My accounts",
  "create-account": "Open account",
  transfer: "Transfer money",
  profile: "My profile",
};

function showPage(page) {
  if (!pageTitles[page]) return;

  currentPage = page;

  document.querySelectorAll(".page-view").forEach((view) => {
    const isActive = view.dataset.page === page;
    view.hidden = !isActive;
    view.classList.toggle("active", isActive);
  });

  document.querySelectorAll("[data-page-target]").forEach((link) => {
    const isActive = link.dataset.pageTarget === page;

    link.classList.toggle("active", isActive);

    if (isActive) {
      link.setAttribute("aria-current", "page");
    } else {
      link.removeAttribute("aria-current");
    }
  });

  $("page-title").textContent = pageTitles[page];

  window.scrollTo({
    top: 0,
    behavior: "smooth",
  });
}

function render() {
  $("guest").hidden = !!session;
  $("app").hidden = !session || !!session.banker;
  $("banker").hidden = !session?.banker;
  document.querySelector(".side-nav").hidden = !!session?.banker;

  if (!session) return;

  const user = session.user || {};

  $("who").value = user.username || "";

  $("welcome-name").textContent =
    (user.full_name || user.username || "there").split(" ")[0];

  $("avatar").textContent =
    (user.full_name || user.username || "S")
      .charAt(0)
      .toUpperCase();

  $("update").elements.full_name.value = user.full_name || "";
  $("update").elements.email.value = user.email || "";
  $("update").elements.password.value = "";

  $("today").textContent = new Date().toLocaleDateString("en-US", {
    weekday: "long",
    month: "long",
    day: "numeric",
    year: "numeric",
  });

  showPage(currentPage);
}

function save(next) {
  session = next;

  if (next) {
    sessionStorage.setItem("session", JSON.stringify(next));
  } else {
    sessionStorage.removeItem("session");
    currentPage = "overview";
  }

  render();

  document.dispatchEvent(new Event("session"));
}

function onSubmit(id, handler) {
  $(id).addEventListener("submit", async (event) => {
    event.preventDefault();

    const form = event.target;
    const button = form.querySelector('button[type="submit"]');

    if (button && button.disabled) return;

    if (button) {
      button.disabled = true;
      button.dataset.originalText = button.textContent;
      button.textContent = "Please wait...";
    }

    try {
      await handler(
        Object.fromEntries(new FormData(form)),
        form
      );
    } catch (error) {
      show(error.message || "Something went wrong.", false);
    } finally {
      if (button) {
        button.disabled = false;
        button.textContent = button.dataset.originalText;
      }
    }
  });
}

// Navigation: sidebar buttons and quick-action buttons.
document.addEventListener("click", (event) => {
  const navigationButton = event.target.closest("[data-page-target]");
  const quickActionButton = event.target.closest("[data-go]");

  const target = navigationButton || quickActionButton;

  if (target && session) {
    showPage(
      navigationButton
        ? navigationButton.dataset.pageTarget
        : quickActionButton.dataset.go
    );
  }
});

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

  show(
    "Registration successful. Check your email for verification.",
    true
  );
});

// Login.
onSubmit("login", async (data, form) => {
  const asBanker = data.as_banker === "on";
  delete data.as_banker;

  const response = await api("POST", "/v1/login_user", data);

  if (!response.access_token || !response.user) {
    throw new Error("Invalid login response from server.");
  }

  // throws 403 for non-bankers, so nothing gets saved
  if (asBanker) {
    await api("GET", "/bank/banker/check", null, response.access_token);
  }

  save({ token: response.access_token, user: response.user, banker: asBanker });
  form.reset();
  show("Welcome back. You are successfully logged in.", true);
});

// Profile update.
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
    showPage("overview");
    return;
  }

  const response = await api(
    "PATCH",
    "/v1/update_user",
    body,
    session.token
  );

  save({ token: session.token, user: response.user });
  showPage("overview");

  show(
    body.email
      ? "Verify your email: link sent to " + body.email + " (valid 15 min). Your old email stays until then."
      : "Your profile has been updated."
  );
});

// Logout.
$("logout").addEventListener("click", () => {
  save(null);
  show("You have been signed out.", true);
});

render();
document.dispatchEvent(new Event("session"));
