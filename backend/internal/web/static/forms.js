// Talks to the JSON API without leaving the page:
//  - forms marked with data-json-form are submitted with fetch. On success the
//    browser goes to data-success-redirect; on failure the message from the
//    API is shown in #form-error.
//  - links marked with data-api-link (e.g. log out) call the API and then go
//    to data-success-redirect.
// Without JavaScript the forms and links still reach the API directly.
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

document.querySelectorAll("a[data-api-link]").forEach((link) => {
  link.addEventListener("click", async (event) => {
    event.preventDefault();
    try {
      await fetch(link.href, { headers: { Accept: "application/json" } });
    } catch {
      // Fall back to a normal navigation, which still calls the API.
      window.location.href = link.href;
      return;
    }
    window.location.href = link.dataset.successRedirect || "/";
  });
});
