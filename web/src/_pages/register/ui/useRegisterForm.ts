import { useState, type FormEvent } from "react";

export function useRegisterForm() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState("");
  const [success, setSuccess] = useState(false);
  const [showPassword, setShowPassword] = useState(false);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const form = event.currentTarget;
    const data = new FormData(form);
    const password = String(data.get("password") ?? "");
    if (Array.from(password).length < 8) {
      setError("Пароль должен содержать не менее 8 символов.");
      return;
    }
    setError("");
    setPending(true);
    try {
      const response = await fetch("/api/users", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ email: data.get("email"), password }),
      });
      if (response.status === 201) {
        setSuccess(true);
        form.reset();
      } else if (response.status === 409) {
        setError("Пользователь с таким email уже существует.");
      } else if (response.status === 400) {
        setError("Проверьте адрес электронной почты и пароль.");
      } else {
        setError("Не удалось создать аккаунт. Попробуйте позже.");
      }
    } catch {
      setError("Не удалось связаться с сервером. Попробуйте позже.");
    } finally {
      setPending(false);
    }
  }

  return { pending, error, success, showPassword, setShowPassword, submit };
}
