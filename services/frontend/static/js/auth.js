"use strict";
const loginForm = document.querySelector("#login-form");
const registerForm = document.querySelector("#register-form");
const message = document.querySelector("#auth-message");
function showMessage(text, isError = false) {
    if (!message)
        return;
    message.textContent = text;
    message.dataset.state = isError ? "error" : "success";
}
async function submitAuthForm(form, endpoint) {
    const formData = new FormData(form);
    const username = String(formData.get("username") ?? "").trim();
    const password = String(formData.get("password") ?? "");
    const passwordConfirmation = String(formData.get("password_confirmation") ?? "");
    if (!username || !password) {
        showMessage("enter your username and password.", true);
        return;
    }
    if (endpoint === "/auth/register" && password !== passwordConfirmation) {
        showMessage("passwords do not match.", true);
        return;
    }
    const submitButton = form.querySelector('button[type="submit"]');
    if (submitButton)
        submitButton.disabled = true;
    showMessage("");
    try {
        const response = await fetch(endpoint, {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
                "Accept": "application/json",
            },
            body: JSON.stringify({ username, password }),
        });
        const data = await response.json();
        if (!response.ok) {
            const errorText = "error" in data ? data.error : undefined;
            if (response.status === 409) {
                showMessage("username already taken.", true);
            }
            else if (response.status === 401) {
                showMessage("invalid username or password.", true);
            }
            else if (response.status === 400) {
                showMessage("check your username and password.", true);
            }
            else {
                showMessage(errorText ?? "something went wrong. try again.", true);
            }
            return;
        }
        if (!("token" in data)) {
            showMessage("server response did not include a token.", true);
            return;
        }
        // Для текущего API сохраняем токен до закрытия вкладки.
        sessionStorage.setItem("pingtower_token", data.token);
        showMessage(endpoint === "/auth/register"
            ? "account created. signing you in…"
            : "signed in. redirecting…");
        window.location.assign("/");
    }
    catch {
        showMessage("could not connect. check your connection and try again.", true);
    }
    finally {
        if (submitButton)
            submitButton.disabled = false;
    }
}
loginForm?.addEventListener("submit", (event) => {
    event.preventDefault();
    void submitAuthForm(loginForm, "/auth/login");
});
registerForm?.addEventListener("submit", (event) => {
    event.preventDefault();
    void submitAuthForm(registerForm, "/auth/register");
});
const themeToggle = document.querySelector("#theme-toggle");
const root = document.documentElement;
function applyTheme(theme) {
    if (theme === "dark") {
        root.dataset.theme = "dark";
    }
    else {
        delete root.dataset.theme;
    }
    if (themeToggle) {
        const darkIsActive = theme === "dark";
        themeToggle.textContent = darkIsActive ? "light mode" : "dark mode";
        themeToggle.setAttribute("aria-label", darkIsActive ? "switch to light theme" : "switch to dark theme");
    }
}
const savedTheme = localStorage.getItem("pingtower-theme");
applyTheme(savedTheme === "dark" ? "dark" : "light");
themeToggle?.addEventListener("click", () => {
    const nextTheme = root.dataset.theme === "dark" ? "light" : "dark";
    localStorage.setItem("pingtower-theme", nextTheme);
    applyTheme(nextTheme);
});
