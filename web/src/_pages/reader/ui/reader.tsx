"use client";
import Link from "next/link";
import { createElement, useEffect, useState, type ReactNode } from "react";

type Article = { url: string; title: string; content: string };
const allowed = new Set([
  "p",
  "h1",
  "h2",
  "h3",
  "h4",
  "h5",
  "h6",
  "ul",
  "ol",
  "li",
  "blockquote",
  "pre",
  "code",
  "strong",
  "em",
  "b",
  "i",
  "br",
]);
function safeContent(content: string): ReactNode {
  const doc = new DOMParser().parseFromString(content, "text/html");
  function convert(node: Node, key: number): ReactNode {
    if (node.nodeType === Node.TEXT_NODE) return node.textContent;
    if (!(node instanceof Element) || !allowed.has(node.localName)) return null;
    return createElement(
      node.localName,
      { key },
      ...Array.from(node.childNodes, convert),
    );
  }
  return Array.from(doc.body.childNodes, convert);
}
export default function Reader({ id }: { id: string }) {
  const [article, setArticle] = useState<Article | null>(null);
  const [error, setError] = useState(false);
  useEffect(() => {
    const controller = new AbortController();
    fetch(`/api/articles/${encodeURIComponent(id)}`, {
      signal: controller.signal,
      cache: "no-store",
    })
      .then((response) => {
        if (!response.ok) throw new Error("unavailable");
        return response.json();
      })
      .then(setArticle)
      .catch(() => {
        if (!controller.signal.aborted) setError(true);
      });
    return () => controller.abort();
  }, [id]);
  return (
    <main className="home reader">
      <Link href="/">← В библиотеку</Link>
      {error ? (
        <p role="alert">Статья недоступна.</p>
      ) : article ? (
        <>
          <h1>{article.title || new URL(article.url).hostname}</h1>
          <a href={article.url} target="_blank" rel="noopener noreferrer">
            Открыть оригинал ↗
          </a>
          <article className="readerContent">
            {safeContent(article.content)}
          </article>
        </>
      ) : (
        <p>Загрузка…</p>
      )}
    </main>
  );
}
