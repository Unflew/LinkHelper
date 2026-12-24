'use client';
import Link from 'next/link';
import { useEffect, useState } from 'react';

export default function Home() {
  const [email, setEmail] = useState<string | null>(null);
  useEffect(() => {
    const controller = new AbortController();
    fetch('/api/sessions/me', { signal: controller.signal }).then(async response => {
      if (response.ok) { const user = await response.json(); setEmail(user.email); }
    }).catch(() => {});
    return () => controller.abort();
  }, []);
  return <main className="home"><p className="homeLabel">LINK HELPER ↗</p><h1>Сохранить сейчас.<br />Прочитать позже.</h1><p>Здесь появится ваша библиотека ссылок.</p>{email ? <p>Вы вошли как {email}</p> : <><Link className="homeLink" href="/register">СОЗДАТЬ АККАУНТ ↗</Link> <Link className="homeLink" href="/login">ВОЙТИ ↗</Link></>}</main>;
}
