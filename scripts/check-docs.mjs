#!/usr/bin/env node
// Keeps the documentation and its translations in order. See docs/translations.md.
//
//   node scripts/check-docs.mjs             check everything (make check-docs)
//   node scripts/check-docs.mjs --fix       rewrite the language links on every page
//   node scripts/check-docs.mjs --done zh   record that a language matches the English now
//
// Needs only Node, no packages.

import { execFileSync } from 'node:child_process';
import { createHash } from 'node:crypto';
import { existsSync, readFileSync, writeFileSync } from 'node:fs';
import path from 'node:path';

// To add a language, add it here: its code, and its name in that language.
const LANGUAGES = {
  zh: '中文',
  es: 'Español',
  'pt-BR': 'Português (Brasil)',
  ja: '日本語',
  fr: 'Français',
  ru: 'Русский',
  de: 'Deutsch',
  ko: '한국어',
  id: 'Bahasa Indonesia',
  tr: 'Türkçe',
  vi: 'Tiếng Việt',
};

// Every page a language needs: the English file, and where the translation goes.
// The English pages stay where GitHub and existing links expect them.
const inDocs = (name) => (lang) => `docs/${lang}/${name}.md`;
const PAGES = {
  'README.md': (lang) => `docs/readme/README.${lang}.md`,
  'docs/README.md': inDocs('README'),
  ...Object.fromEntries(
    [
      'setup',
      'deployment',
      'troubleshooting',
      'configuration',
      'security',
      'maintenance',
      'architecture',
      'glossary',
      'api',
      'testing',
      'performance',
      'design-decisions',
    ].map((name) => [`docs/${name}.md`, inDocs(name)])
  ),
  '.github/CONTRIBUTING.md': inDocs('contributing'),
  '.github/SECURITY.md': inDocs('security-policy'),
  'web/website/README.md': inDocs('website'),
  'web/chrome-extension/README.md': inDocs('chrome-extension'),
  'COMMERCIAL.md': inDocs('licensing'),
};

// Legal texts and the changelog exist only in English. A translation may link
// to them, but has to explain in its own words what the reader needs to know.
const ENGLISH_ONLY = [
  'LICENSE',
  'COMMERCIAL.md',
  'CHANGELOG.md',
  'CITATION.cff',
  '.github/CLA.md',
  '.github/CODE_OF_CONDUCT.md',
  'docs/translations.md', // for people working from the English pages
];

process.chdir(path.join(import.meta.dirname, '..'));
const read = (file) => readFileSync(file, 'utf8');
const languages = Object.keys(LANGUAGES);

const SWITCHER = /<!-- languages -->[\s\S]*?<!-- \/languages -->/;
const STAMP = /\n*<!-- translated from (\S+) ([0-9a-f]{12}) -->\n*$/;

// Changes whenever the English page does, apart from its language links.
const fingerprint = (file) =>
  createHash('sha256').update(read(file).replace(SWITCHER, '')).digest('hex').slice(0, 12);

function switcher(source, file) {
  const link = (name, target) =>
    target === file ? `**${name}**` : `[${name}](${path.relative(path.dirname(file), target)})`;
  const links = [
    link('English', source),
    ...languages.map((lang) => link(LANGUAGES[lang], PAGES[source](lang))),
  ];
  // Blank lines, because Prettier adds them to the pages it formats.
  return `<!-- languages -->\n\n${links.join(' · ')}\n\n<!-- /languages -->`;
}

// Page → its English source, for every page that shows language links. The
// commercial licence is left alone: its translation is only an explanation.
const switcherPages = Object.entries(PAGES).flatMap(([source, target]) => [
  ...(source === 'COMMERCIAL.md' ? [] : [[source, source]]),
  ...languages.map((lang) => [target(lang), source]),
]);

const [command, argument] = process.argv.slice(2);

if (command === '--fix') {
  for (const [file, source] of switcherPages) {
    if (!existsSync(file)) continue;
    const text = read(file);
    const links = switcher(source, file);
    const next = SWITCHER.test(text)
      ? text.replace(SWITCHER, () => links)
      : text.replace(/^# .*$/m, (title) => `${title}\n\n${links}`);
    if (next !== text) writeFileSync(file, next);
  }
  console.log('Language links updated.');
} else if (command === '--done') {
  if (!LANGUAGES[argument]) fail([`--done needs one of: ${languages.join(', ')}`]);
  for (const [source, target] of Object.entries(PAGES)) {
    const file = target(argument);
    if (!existsSync(file)) continue;
    const stamp = `\n\n<!-- translated from ${source} ${fingerprint(source)} -->\n`;
    writeFileSync(file, read(file).replace(STAMP, '').trimEnd() + stamp);
  }
  console.log(`${LANGUAGES[argument]} marked as up to date.`);
} else {
  check();
}

function check() {
  const problems = [];
  const outdated = [];

  for (const lang of languages) {
    for (const [source, target] of Object.entries(PAGES)) {
      const file = target(lang);
      if (!existsSync(file)) {
        problems.push(`${file} is missing (translation of ${source})`);
        continue;
      }
      const stamp = read(file).match(STAMP);
      if (stamp?.[2] !== fingerprint(source)) outdated.push(`${file} (${source} has changed)`);
    }
  }

  for (const [file, source] of switcherPages) {
    if (existsSync(file) && !read(file).includes(switcher(source, file))) {
      problems.push(`${file} has old language links. Run: node scripts/check-docs.mjs --fix`);
    }
  }

  const translatedFrom = new Map(
    languages.flatMap((lang) => Object.values(PAGES).map((target) => [target(lang), lang]))
  );
  const files = execFileSync('git', ['ls-files', '-zco', '--exclude-standard', '*.md'], {
    encoding: 'utf8',
  })
    .split('\0')
    .filter((file) => file && existsSync(file));

  for (const file of files) {
    const lang = translatedFrom.get(file);
    for (const link of links(read(file).replace(SWITCHER, ''))) {
      const [target, anchor] = link.split('#');
      const resolved = target ? path.normalize(path.join(path.dirname(file), target)) : file;
      if (!existsSync(resolved)) {
        problems.push(`${file} links to ${link}, which doesn't exist`);
        continue;
      }
      if (anchor && resolved.endsWith('.md') && !anchors(resolved).has(decodeURI(anchor))) {
        problems.push(`${file} links to ${link}, but that heading doesn't exist`);
      }
      // A translation that sends people to another language isn't finished.
      const other =
        resolved.endsWith('.md') &&
        translatedFrom.get(resolved) !== lang &&
        !ENGLISH_ONLY.includes(resolved);
      if (lang && other) {
        problems.push(`${file} links to ${link}, which isn't in ${LANGUAGES[lang]}`);
      }
    }
  }

  if (outdated.length) {
    console.warn(`Translations to update (not an error):\n  ${outdated.join('\n  ')}`);
  }
  if (problems.length) fail(problems);
  console.log(`Docs OK: ${files.length} pages, ${languages.length + 1} languages.`);
}

/** The relative links in a page, leaving out code and comments. */
function links(text) {
  const prose = text.replace(/<!--[\s\S]*?-->/g, '').replace(/```[\s\S]*?```/g, '');
  return [...prose.matchAll(/\]\(([^)\s]+)\)/g)]
    .map(([, link]) => link)
    .filter((link) => !/^(https?:|mailto:)/.test(link));
}

/** The anchors GitHub gives a page's headings. */
function anchors(file) {
  const seen = new Map();
  const headings = read(file)
    .replace(/```[\s\S]*?```/g, '')
    .matchAll(/^#+ (.*)$/gm);
  return new Set(
    [...headings].map(([, heading]) => {
      const slug = heading
        .replace(/\[([^\]]*)\]\([^)]*\)/g, '$1')
        .trim()
        .toLowerCase()
        .replace(/[^\p{L}\p{M}\p{N}\p{Pc}\- ]/gu, '')
        .replaceAll(' ', '-');
      const count = seen.get(slug) ?? 0;
      seen.set(slug, count + 1);
      return count ? `${slug}-${count}` : slug;
    })
  );
}

function fail(problems) {
  console.error(`Docs problems:\n  ${problems.join('\n  ')}`);
  process.exit(1);
}
