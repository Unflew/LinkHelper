"use client";
import Link from "next/link";
import { useEffect, useState } from "react";

type Article = { id: number; url: string; status: string };

export default function Home() {
  const [email, setEmail] = useState<string | null>(null);
  const [articles, setArticles] = useState<Article[]>([]);
  const [url, setUrl] = useState("");
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [saving, setSaving] = useState(false);
  const [listError, setListError] = useState("");
  useEffect(() => {
    const controller = new AbortController();
    async function load() {
      try {
        const response = await fetch("/api/sessions/me", {
          signal: controller.signal,
        });
        if (!response.ok) return;
        const user = await response.json();
        setEmail(user.email);
        const list = await fetch("/api/articles", {
          signal: controller.signal,
        });
        if (!list.ok) throw new Error("library");
        setArticles(await list.json());
      } catch {
        if (!controller.signal.aborted)
          setListError("Не удалось загрузить библиотеку. Обновите страницу.");
      } finally {
        if (!controller.signal.aborted) setLoading(false);
      }
    }
    void load();
    return () => controller.abort();
  }, []);
  async function save(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    try {
      const parsed = new URL(url);
      if (
        !["http:", "https:"].includes(parsed.protocol) ||
        !parsed.hostname ||
        parsed.username ||
        parsed.password ||
        url.trim() !== url ||
        /\s/.test(url)
      )
        throw new Error("invalid");
    } catch {
      setError("Введите корректную ссылку HTTP или HTTPS.");
      return;
    }
    setSaving(true);
    setError("");
    try {
      const response = await fetch("/api/articles", {
        method: "POST",
        headers: {
          "Content-Type": "application/json",
          "X-Requested-With": "XMLHttpRequest",
        },
        body: JSON.stringify({ url }),
      });
      if (response.status === 400) {
        setError("Введите корректную ссылку HTTP или HTTPS.");
        return;
      }
      if (!response.ok) throw new Error("save");
      const article = await response.json();
      setArticles((current) => [article, ...current]);
      setUrl("");
    } catch {
      setError("Не удалось сохранить ссылку. Попробуйте ещё раз.");
    } finally {
      setSaving(false);
    }
  }
  return (
    <main className="home">
      <p className="homeLabel">LINK HELPER ↗</p>
      <h1>
        Сохранить сейчас.
        <br />
        Прочитать позже.
      </h1>
      {loading ? (
        <p>Загрузка…</p>
      ) : email ? (
        <>
          <p>Вы вошли как {email}</p>
          <section className="library" aria-labelledby="library-title">
            <h2 id="library-title">Ваша библиотека</h2>
            <form className="linkForm" onSubmit={save} noValidate>
              <label htmlFor="article-url">Ссылка на статью</label>
              <div className="linkFormRow">
                <input
                  id="article-url"
                  type="url"
                  placeholder="https://example.com/article"
                  value={url}
                  onChange={(event) => setUrl(event.target.value)}
                  aria-invalid={!!error}
                  aria-describedby={error ? "link-error" : undefined}
                />
                <button disabled={saving} type="submit">
                  {saving ? "Сохраняем…" : "Сохранить"}
                </button>
              </div>
              {error && (
                <p id="link-error" className="linkError" role="alert">
                  {error}
                </p>
              )}
            </form>
            {listError && <p role="alert">{listError}</p>}
            {!listError && articles.length === 0 && (
              <p>Здесь появятся сохранённые ссылки.</p>
            )}
            <ul className="articleList">
              {articles.map((article, index) => (
                <li className="articleCard" key={article.id ?? index}>
                  <span className="articleStatus">Обрабатывается</span>
                  <span className="articleHost">
                    {new URL(article.url).hostname}
                  </span>
                  <a
                    href={article.url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    Открыть оригинал ↗
                  </a>
                </li>
              ))}
            </ul>
          </section>
        </>
      ) : (
        <>
          <p>Здесь появится ваша библиотека ссылок.</p>
          <Link className="homeLink" href="/register">
            СОЗДАТЬ АККАУНТ ↗
          </Link>{" "}
          <Link className="homeLink" href="/login">
            ВОЙТИ ↗
          </Link>
        </>
      )}
    </main>
  );
}
