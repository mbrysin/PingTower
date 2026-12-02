interface AuthUser {
  id: number;
  username: string;
}

interface RefreshResponse {
  access_token: string;
}

const accountSlot = document.querySelector<HTMLDivElement>("#header-account");

if (accountSlot) {
  void renderAccountControl(accountSlot);
}

async function renderAccountControl(slot: HTMLDivElement): Promise<void> {
  try {
    const refreshResponse = await fetch("/auth/refresh", {
      method: "POST",
      headers: { Accept: "application/json" },
      credentials: "same-origin",
    });

    if (refreshResponse.status === 401) {
      showLoginButton(slot);
      return;
    }

    if (!refreshResponse.ok) {
      throw new Error(
        `Ошибка обновления токена: HTTP ${refreshResponse.status}`,
      );
    }

    const { access_token: accessToken } =
      (await refreshResponse.json()) as RefreshResponse;

    const response = await fetch("/api/me", {
      headers: {
        Accept: "application/json",
        Authorization: `Bearer ${accessToken}`,
      },
    });

    if (response.status === 401) {
      showLoginButton(slot);
      return;
    }

    if (!response.ok) {
      throw new Error(`Ошибка проверки авторизации: HTTP ${response.status}`);
    }

    const user = (await response.json()) as AuthUser;

    if (!user.username) {
      throw new Error("Сервер не вернул username");
    }

    showUserAvatar(slot, user.username);
  } catch (error) {
    console.error("Не удалось проверить авторизацию:", error);
  }
}

function showLoginButton(slot: HTMLDivElement): void {
  const link = document.createElement("a");
  link.className = "header-account__button";
  link.href = "/authorize";
  link.textContent = "+";
  link.setAttribute("aria-label", "Login or create account");
  link.title = "Login or create account";

  slot.replaceChildren(link);
}

function showUserAvatar(slot: HTMLDivElement, username: string): void {
  const avatar = document.createElement("a");
  avatar.className = "header-account__avatar";
  avatar.href = "/profile";
  avatar.textContent = [...username.trim()][0]?.toUpperCase() ?? "?";
  avatar.title = username;
  avatar.setAttribute("aria-label", `Profile: ${username}`);

  slot.replaceChildren(avatar);
}
