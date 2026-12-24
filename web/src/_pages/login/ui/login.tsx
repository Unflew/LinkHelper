'use client';
import Link from 'next/link';
import { useLoginForm } from './useLoginForm';
import styles from './login.module.css';

export function LoginPage() {
  const { pending, error, success, show, setShow, submit } = useLoginForm();
  return <div className={styles.page}>
    <header className={styles.header}><Link href="/" className={styles.brand}><span>↗</span> LINK HELPER.</Link><Link href="/">НА ГЛАВНУЮ ↗</Link></header>
    <main className={styles.main}>
      <section className={styles.intro}><p className={styles.eyebrow}>ВАША БИБЛИОТЕКА ЖДЁТ</p><h1>Вернитесь<br />к важному<span>.</span></h1><p>Войдите, чтобы вернуться в аккаунт.</p></section>
      <section className={styles.panel} aria-labelledby="login-title">
        {success ? <div role="status"><p className={styles.eyebrow}>ГОТОВО / 01</p><h2 id="login-title">Вы вошли в аккаунт</h2><p>Вход выполнен. Библиотека ссылок появится позже.</p><Link className={styles.primary} href="/">НА ГЛАВНУЮ <span>↗</span></Link></div> : <>
          <p className={styles.eyebrow}>С РАДОСТЬЮ ВИДИМ ВАС СНОВА</p><h2 id="login-title">Войти в аккаунт<span>.</span></h2><p className={styles.description}>Введите почту и пароль, указанные при регистрации.</p>
          <form onSubmit={submit} className={styles.form}>
            <label htmlFor="login-email">Электронная почта</label><input id="login-email" name="email" type="email" autoComplete="email" required />
            <label htmlFor="login-password">Пароль</label><div className={styles.password}><input id="login-password" name="password" type={show ? 'text' : 'password'} autoComplete="current-password" required aria-describedby={error ? 'login-error' : undefined} /><button type="button" onClick={() => setShow(!show)}>{show ? 'Скрыть' : 'Показать'}</button></div>
            {error && <p id="login-error" className={styles.error} role="alert">{error}</p>}
            <button type="submit" className={styles.primary} disabled={pending}>{pending ? 'Входим…' : 'Войти'} <span aria-hidden="true">↗</span></button>
          </form>
          <p className={styles.signup}>Ещё нет аккаунта? <Link href="/register">Зарегистрироваться</Link></p>
        </>}
      </section>
    </main>
    <footer className={styles.footer}>© LINK HELPER <span>СОХРАНИТЬ СЕЙЧАС. ПРОЧИТАТЬ ПОЗЖЕ.</span></footer>
  </div>;
}
