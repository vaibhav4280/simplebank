
(async () => {
  const params = new URLSearchParams(location.search);

  try {
    const response = await api(
      "GET",
      "/v1/verify_email?" + params.toString()
    );

    if (response.is_verified) {
      show("Your email has been successfully verified.", true);
    } else {
      show("Your email could not be verified.", false);
    }
  } catch (error) {
    show(
      "Verification failed. Your link may be invalid, expired or already used. " +
      error.message,
      false
    );
  }
})();
