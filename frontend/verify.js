(async () => {
  const query = new URLSearchParams(location.search);
  try {
    const res = await api("GET", "/v1/verify_email?" + query);
    show(res.is_verified ? "Email verified." : "Not verified.", res.is_verified);
  } catch (err) {
    show("Link is invalid, used or expired. " + err.message, false);
  }
})();