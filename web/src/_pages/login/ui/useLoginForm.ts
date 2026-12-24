import { useState, type FormEvent } from "react";

export function useLoginForm() {
  const [pending, setPending] = useState(false);
  const [error, setError] = useState('');
  const [success, setSuccess] = useState(false);
  const [show, setShow] = useState(false);
  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    const data = new FormData(event.currentTarget);
    setError(''); setPending(true);
    try {
      const response = await fetch('/api/sessions', { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ email: data.get('email'), password: data.get('password') }) });
      if (response.ok) setSuccess(true);
      else if (response.status === 401) setError('Неверная почта или пароль. Проверьте данные и попробуйте снова.');
      else setError('Не удалось войти. Попробуйте позже.');
    } catch { setError('Не удалось связаться с сервером. Попробуйте позже.'); }
    finally { setPending(false); }
  }
  return { pending, error, success, show, setShow, submit };
}
