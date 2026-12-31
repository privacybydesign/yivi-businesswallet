import { useEffect } from "react";
import { useQuery } from "@tanstack/react-query";
import { useSearchParams } from "react-router";
import { useTranslation } from "react-i18next";
import * as React from "react";
import {
  DEFAULT_LANGUAGE,
  SUPPORTED_LANGUAGES,
  reportLanguageFailure,
  showLanguage,
} from "../i18n";
import type { Language } from "../i18n";
import { PRIVACY_LANGUAGE_PARAM, parsePolicy } from "../lib/policy-document";
import type { PolicyBlock, PolicyInline } from "../lib/policy-document";
import { LanguageSwitcher, Logo } from "../ui";

// Each language's statement is its own chunk, fetched when it is read.
const STATEMENTS: Record<Language, () => Promise<string>> = {
  en: () => import("../content/privacy/en.md?raw").then((m) => m.default),
  nl: () => import("../content/privacy/nl.md?raw").then((m) => m.default),
};

const HEADINGS = {
  1: "font-display text-ink text-[28px] leading-tight font-bold",
  2: "font-display text-ink mt-6 text-[20px] font-bold",
  3: "text-ink mt-3 text-[16px] font-semibold",
} as const;
const BODY = "text-ink text-[14.5px] leading-relaxed";
const CELL = "border-line border-b px-3 py-2 text-left align-top";

function asLanguage(value: string | null | undefined): Language | undefined {
  return SUPPORTED_LANGUAGES.find((language) => language === value);
}

// The Yivi Business Wallet's own privacy statement: public, and linked from
// the consent screen of an identity check, the login page and the profile.
// A link can name the language to read it in (?lang=), as a hosted page shows
// a language the visitor never chose in the wallet.
export default function Privacy(): React.JSX.Element {
  const { t, i18n } = useTranslation();
  const [params] = useSearchParams();
  const asked = asLanguage(params.get(PRIVACY_LANGUAGE_PARAM));
  useEffect(() => {
    // Not changeLanguage: a link must not overwrite the visitor's own choice.
    if (asked) showLanguage(asked).catch(reportLanguageFailure);
  }, [asked]);
  const language =
    asLanguage(i18n.resolvedLanguage ?? i18n.language) ?? DEFAULT_LANGUAGE;
  const statement = useQuery({
    queryKey: ["privacy-statement", language],
    queryFn: async () => parsePolicy(await STATEMENTS[language]()),
    staleTime: Infinity,
  });

  let body: React.ReactNode = (
    <p className="text-ink-soft text-[13px]">{t("common.loading")}</p>
  );
  if (statement.data !== undefined) {
    body = keyed(statement.data).map(([key, block]) => (
      <Block key={key} block={block} />
    ));
  } else if (statement.isError) {
    body = (
      <p role="alert" className="text-error text-[13.5px]">
        {t("privacy.loadError")}
      </p>
    );
  }

  return (
    <div className="bg-surface-2 min-h-screen px-4 py-8">
      <div className="mx-auto flex w-full max-w-[760px] flex-col gap-6">
        <div className="flex items-center justify-between gap-4">
          <Logo />
          <LanguageSwitcher />
        </div>
        <main
          lang={language}
          className="bg-surface border-line rounded-yivi flex flex-col gap-3 border p-6 sm:p-10"
        >
          {body}
        </main>
      </div>
    </div>
  );
}

// Each item with a key from its content, numbered where two are the same.
function keyed<T>(items: readonly T[]): [string, T][] {
  const seen = new Map<string, number>();
  return items.map((item) => {
    const text = JSON.stringify(item);
    const count = seen.get(text) ?? 0;
    seen.set(text, count + 1);
    return [`${count}:${text}`, item];
  });
}

function Inline({
  content,
}: Readonly<{ content: PolicyInline[] }>): React.JSX.Element {
  return (
    <>
      {keyed(content).map(([key, part]) => {
        if (part.kind === "bold") {
          return <strong key={key}>{part.text}</strong>;
        }
        if (part.kind === "code") {
          return (
            <code key={key} className="bg-surface-2 rounded px-1 text-[13px]">
              {part.text}
            </code>
          );
        }
        if (part.kind === "link") {
          return (
            <a
              key={key}
              href={part.href}
              className="text-link font-semibold wrap-anywhere hover:underline"
            >
              {part.text}
            </a>
          );
        }
        return <React.Fragment key={key}>{part.text}</React.Fragment>;
      })}
    </>
  );
}

function Block({ block }: Readonly<{ block: PolicyBlock }>): React.JSX.Element {
  switch (block.kind) {
    case "heading": {
      const Tag = `h${block.level}` as const;
      return (
        <Tag id={block.id} className={HEADINGS[block.level]}>
          {block.text}
        </Tag>
      );
    }
    case "paragraph":
      return (
        <p className={BODY}>
          <Inline content={block.content} />
        </p>
      );
    case "list":
      return (
        <ul className={`${BODY} flex list-disc flex-col gap-1 pl-5`}>
          {keyed(block.items).map(([key, item]) => (
            <li key={key}>
              <Inline content={item} />
            </li>
          ))}
        </ul>
      );
    case "table":
      return (
        <div className="overflow-x-auto">
          <table className="text-ink w-full border-collapse text-[13.5px] leading-snug">
            <thead>
              <tr>
                {keyed(block.head).map(([key, cell]) => (
                  <th key={key} scope="col" className={`${CELL} font-semibold`}>
                    <Inline content={cell} />
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {keyed(block.rows).map(([rowKey, row]) => (
                <tr key={rowKey}>
                  {keyed(row).map(([key, cell]) => (
                    <td key={key} className={CELL}>
                      <Inline content={cell} />
                    </td>
                  ))}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      );
  }
}
