(function () {
  const pageByLabel = new Map([
    ["home", "luxury-landing-page.html"],
    ["weddinghub", "luxury-landing-page.html"],
    ["log in", "sign-in.html"],
    ["sign in", "sign-in.html"],
    ["forgot password?", "reset-password.html"],
    ["back to sign in", "sign-in.html"],
    ["create account", "create-account.html"],
    ["create your boutique experience", "create-account.html"],
    ["get started", "create-account.html"],
    ["get started free", "create-account.html"],
    ["get started for free", "create-account.html"],
    ["start creating", "create-account.html"],
    ["begin your heritage", "create-account.html"],
    ["dashboard", "dashboard.html"],
    ["continue to dashboard", "dashboard.html"],
    ["guest list", "guest-list-manager.html"],
    ["guests", "guest-list-manager.html"],
    ["analytics", "wedding-analytics.html"],
    ["gallery", "gallery-management.html"],
    ["view full gallery", "gallery-management.html"],
    ["settings", "user-settings-profile.html"],
    ["profile", "user-settings-profile.html"],
    ["invitations", "invitations-stationery.html"],
    ["start designing", "invitations-stationery.html"],
    ["view catalog", "invitations-stationery.html"],
    ["select plan", "create-account.html"],
    ["contact sales", "user-settings-profile.html"],
    ["customize", "invitations-stationery.html"],
    ["open editor", "invitations-stationery.html"],
    ["templates", "sarah-james-wedding.html"],
    ["view templates", "sarah-james-wedding.html"],
    ["rsvp", "rsvp-form.html"],
    ["submit response", "rsvp-confirmation.html"],
    ["add guest", "guest-list-manager.html"],
    ["import csv", "guest-list-manager.html"],
    ["download csv", "guest-list-manager.html"],
    ["send reminders", "guest-list-manager.html"],
    ["view all activity", "wedding-analytics.html"],
    ["view all", "wedding-analytics.html"],
    ["upload photos", "gallery-management.html"],
    ["share album", "gallery-management.html"],
    ["download", "gallery-management.html"],
    ["support", "welcome.html"],
    ["upgrade storage", "user-settings-profile.html"],
    ["add to calendar", "dashboard.html"],
    ["view website", "sarah-james-wedding.html"],
    ["contact", "user-settings-profile.html"],
    ["contact us", "user-settings-profile.html"],
    ["contact support", "user-settings-profile.html"],
    ["help center", "welcome.html"],
    ["privacy policy", "luxury-landing-page.html"],
    ["terms of service", "luxury-landing-page.html"],
  ]);

  const iconTargets = new Map([
    ["dashboard", "dashboard.html"],
    ["group", "guest-list-manager.html"],
    ["bar_chart", "wedding-analytics.html"],
    ["photo_library", "gallery-management.html"],
    ["mail", "invitations-stationery.html"],
    ["settings", "user-settings-profile.html"],
    ["person", "user-settings-profile.html"],
    ["logout", "sign-in.html"],
    ["add", "guest-list-manager.html"],
  ]);

  function normalizedText(element) {
    return element.textContent.replace(/\s+/g, " ").trim().toLowerCase();
  }

  function targetFor(element) {
    const explicit = element.getAttribute("data-page");
    if (explicit) return explicit;

    const icon = element.querySelector(".material-symbols-outlined");
    if (icon) {
      const iconName = icon.textContent.trim().toLowerCase();
      if (iconTargets.has(iconName)) return iconTargets.get(iconName);
    }

    const label = normalizedText(element)
      .replace(/\b(arrow_forward|chevron_right|download|upload|ios_share|add|notifications|help_outline)\b/g, "")
      .replace(/\s+/g, " ")
      .trim();
    return pageByLabel.get(label);
  }

  document.addEventListener("DOMContentLoaded", function () {
    document.querySelectorAll('a[href="#"]').forEach(function (link) {
      const target = targetFor(link);
      if (target) {
        link.setAttribute("href", target);
      }
    });

    document.querySelectorAll("button").forEach(function (button) {
      if (button.type === "submit") return;
      if (button.getAttribute("onclick")) return;

      const target = targetFor(button);
      if (target) {
        button.addEventListener("click", function () {
          window.location.href = target;
        });
      }
    });
  });
})();
