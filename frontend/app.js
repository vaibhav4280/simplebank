const $ = (id) => document.getElementById(id);
let session = JSON.parse(sessionStorage.getItem("session"));

function render() {
  $("guest").hidden = !!session;
  $("profile").hidden = !session;
  if (!session) return;
  const form = $("update");
  $("who").textContent = session.user.username;
  form.full_name.value = session.user.full_name;
  form.email.value = session.user.email;
  form.password.value = "";
}

function save(next) {
  session = next;
  if (next) sessionStorage.setItem("session", JSON.stringify(next));
  else sessionStorage.removeItem("session");
  render();
}

function onSubmit(id, handler) {
  $(id).addEventListener("submit", async (e) => {
    e.preventDefault();
    const form = e.target;
    const button = form.querySelector("button");
    button.disabled = true;
    try {
      await handler(Object.fromEntries(new FormData(form)), form);
    } catch (err) {
      show(err.message, false);
    } finally {
      button.disabled = false;
    }
  });
}

onSubmit("register", async (data, form) => {
  await api("POST", "/v1/create_user", data);
  form.reset();
  show("Account created. Check your email, then log in.", true);
});

onSubmit("login", async (data, form) => {
  const res = await api("POST", "/v1/login_user", data);
  form.reset();
  save({ token: res.access_token, user: res.user });
  show("Logged in.", true);
});

onSubmit("update", async (data) => {
  const body = { username: session.user.username };
  if (data.full_name && data.full_name !== session.user.full_name) body.full_name = data.full_name;
  if (data.email && data.email !== session.user.email) body.email = data.email;
  if (data.password) body.password = data.password;

  const res = await api("PATCH", "/v1/update_user", body, session.token);
  save({ token: session.token, user: res.user });
  show("Profile updated.", true);
});

$("logout").addEventListener("click", () => {
  save(null);
  show("Logged out.", true);
});

render();
document.dispatchEvent(new Event("session"));