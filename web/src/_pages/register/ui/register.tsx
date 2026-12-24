"use client";

import Link from "next/link";
import { useRegisterForm } from "./useRegisterForm";
import styles from "./register.module.css";

export function RegisterPage() {
  const { pending, error, success, showPassword, setShowPassword, submit } = useRegisterForm();
  return (
    <div className={styles.page}>
      <header className={styles.header}>
        <Link href="/" className={styles.brand}><span className={styles.brandMark}>↗</span> LINK HELPER<span className={styles.brandDot}>.</span></Link>
        <span className={styles.headerNote}>ВАШЕ ПРОСТРАНСТВО ДЛЯ ЧТЕНИЯ</span>
        <Link className={styles.back} href="/">НА ГЛАВНУЮ <span>↗</span></Link>
      </header>
      <main className={styles.main}>
        <section className={styles.intro}>
          <div className={styles.eyebrow}><span className={styles.square} /> МЕНЬШЕ ШУМА. БОЛЬШЕ СМЫСЛА.</div>
          <h1>Хорошие ссылки<br /><span>заслуживают</span><br />внимания<span className={styles.period}>.</span></h1>
          <p>Сохраняйте то, что важно, и возвращайтесь к этому, когда будет время.</p>
          <div className={styles.introBottom}><span>ВАША БИБЛИОТЕКА НАЧИНАЕТСЯ ЗДЕСЬ</span><span>01 — 01</span></div>
        </section>
        <section className={styles.formSection} aria-labelledby="register-title">
          <div className={styles.formTop}><span>НАЧНИТЕ СЕЙЧАС</span><span>↘</span></div>
          {success ? <div className={styles.success} role="status"><div className={styles.index}>ГОТОВО / 01</div><h2 id="register-title">Аккаунт<br />создан.</h2><p>Регистрация прошла успешно. Теперь вы можете войти в аккаунт.</p><Link className={styles.button} href="/login">ВОЙТИ <span>↗</span></Link></div> : <>
            <div className={styles.heading}><div className={styles.index}>АККАУНТ / 01</div><h2 id="register-title">Создать<br />аккаунт<span>.</span></h2><p>Всё начинается с первого шага.</p></div>
            <form onSubmit={submit} className={styles.form}>
              <div className={styles.field}><label htmlFor="email">ЭЛЕКТРОННАЯ ПОЧТА <span>01</span></label><input id="email" name="email" type="email" autoComplete="email" placeholder="you@example.com" required /></div>
              <div className={styles.field}><label htmlFor="password">ПАРОЛЬ <span>02</span></label><div className={styles.password}><input id="password" name="password" type={showPassword ? "text" : "password"} autoComplete="new-password" placeholder="Не менее 8 символов" required /><button type="button" onClick={() => setShowPassword(!showPassword)} aria-label={showPassword ? "Скрыть пароль" : "Показать пароль"}>{showPassword ? "СКРЫТЬ" : "ПОКАЗАТЬ"}</button></div><p className={styles.hint}>Минимум 8 символов</p></div>
              {error && <p className={styles.error} role="alert">{error}</p>}
              <button className={styles.button} type="submit" disabled={pending}>{pending ? "СОЗДАЁМ АККАУНТ..." : "СОЗДАТЬ АККАУНТ"}<span>↗</span></button>
            </form>
            <p className={styles.note}>СОХРАНЯЙТЕ ИДЕИ. ЧИТАЙТЕ В СВОЁМ ТЕМПЕ.</p>
          </>}
        </section>
      </main>
      <footer className={styles.footer}><span>© LINK HELPER</span><span>СОХРАНИТЬ СЕЙЧАС. ПРОЧИТАТЬ ПОЗЖЕ.</span><span>СДЕЛАНО ДЛЯ ВАШИХ ИДЕЙ ↗</span></footer>
    </div>
  );
}
