// Submits forms marked with data-json-form to the JSON API without a page
// reload. On success the browser goes to data-success-redirect; on failure
// the message from the API is shown in #form-error.
document.querySelectorAll("form[data-json-form]").forEach((form) => {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    const errorBox = document.getElementById("form-error");
    errorBox.hidden = true;

    let response;
    let body = {};
    try {
      response = await fetch(form.action, {
        method: "POST",
        body: new URLSearchParams(new FormData(form)),
        headers: { Accept: "application/json" },
      });
      body = await response.json();
    } catch {
      errorBox.textContent = "Could not reach the server. Please try again.";
      errorBox.hidden = false;
      return;
    }

    if (response.ok) {
      window.location.href = form.dataset.successRedirect || "/";
      return;
    }

    const message = body.message || (body.detail && body.detail.map((d) => d.msg).join(", "));
    errorBox.textContent = message || "Something went wrong.";
    errorBox.hidden = false;
  });
});
