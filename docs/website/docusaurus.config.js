// @ts-check
// `@type` JSDoc annotations allow editor autocompletion and type checking
// (when paired with `@ts-check`).
// There are various equivalent ways to declare your Docusaurus config.
// See: https://docusaurus.io/docs/api/docusaurus-config

import {createHash} from 'node:crypto';
import {readFileSync} from 'node:fs';
import {themes as prismThemes} from 'prism-react-renderer';

// This runs in Node.js - Don't use client-side code here (browser APIs, JSX...)

// Every published version is its own site under the GitHub Pages root: the
// latest release at the root, each release under /vX.Y.Z/, main under /next/
// (see .github/workflows/docs.yml). The build says which one it is.
const siteRoot = '/linux-mcp-daemon/';
const baseUrl = process.env.DOCS_BASE_URL || siteRoot;
// Keep the small navigation logo in the first response, even on a cold Pages cache.
const navbarMark = readFileSync(require.resolve('./static/img/logo.webp')).toString('base64');
const badgeVersion = createHash('sha256')
  .update(readFileSync(require.resolve('./static/img/mcpd-badge.webp')))
  .digest('hex').slice(0, 12);
const docsVersion = process.env.DOCS_VERSION || 'next';

/** @type {import('@docusaurus/types').Config} */
const config = {
  title: 'Linux MCPd',
  tagline: 'Securely bridging AI agents to the Linux host via MCP',
  favicon: 'img/favicon.ico',

  // Future flags, see https://docusaurus.io/docs/api/docusaurus-config#future
  future: {
    v4: true, // Improve compatibility with the upcoming Docusaurus v4
  },

  // Set the production url of your site here
  url: 'https://nucleusv.github.io',
  // Set the /<baseUrl>/ pathname under which your site is served
  baseUrl,
  customFields: {siteRoot, docsVersion, badgeVersion},

  // docs/imgs holds images shared with the repo README (e.g. the
  // architecture diagram), served from here too so there's one copy.
  staticDirectories: ['static', '../imgs'],

  // GitHub pages deployment config (also used to build "Edit this page" links).
  organizationName: 'nucleusv', // Usually your GitHub org/user name.
  projectName: 'linux-mcp-daemon', // Usually your repo name.
  deploymentBranch: 'gh-pages',

  onBrokenLinks: 'throw',

  // Even if you don't use internationalization, you can use this field to set
  // useful metadata like html lang. For example, if your site is Chinese, you
  // may want to replace "en" with "zh-Hans".
  i18n: {
    defaultLocale: 'en',
    locales: ['en'],
  },

  // Offline search: the index is built with the site, so every published
  // version (/next/, /vX.Y.Z/, the root) searches its own pages only.
  themes: [
    [
      '@easyops-cn/docusaurus-search-local',
      /** @type {import("@easyops-cn/docusaurus-search-local").PluginOptions} */
      ({
        hashed: true,
        docsRouteBasePath: '/',
        indexDocs: true,
        indexBlog: false,
        indexPages: false,
        highlightSearchTermsOnTargetPage: true,
        explicitSearchResultPath: true,
        searchResultLimits: 8,
      }),
    ],
  ],

  presets: [
    [
      'classic',
      /** @type {import('@docusaurus/preset-classic').Options} */
      ({
        docs: {
          sidebarPath: './sidebars.js',
          routeBasePath: '/',
          // Please change this to your repo.
          // Remove this to remove the "edit this page" links.
          editUrl:
            'https://github.com/nucleusv/linux-mcp-daemon/tree/main/docs/website/',
        },
        blog: {
          showReadingTime: true,
          feedOptions: {
            type: ['rss', 'atom'],
            xslt: true,
          },
          // Please change this to your repo.
          // Remove this to remove the "edit this page" links.
          editUrl:
            'https://github.com/nucleusv/linux-mcp-daemon/tree/main/docs/website/',
          // Useful options to enforce blogging best practices
          onInlineTags: 'warn',
          onInlineAuthors: 'warn',
          onUntruncatedBlogPosts: 'warn',
        },
        theme: {
          customCss: './src/css/custom.css',
        },
      }),
    ],
  ],

  themeConfig:
    /** @type {import('@docusaurus/preset-classic').ThemeConfig} */
    ({
      image: 'img/mcpd-social-card.jpg',
      colorMode: {
        respectPrefersColorScheme: true,
      },
      ...(docsVersion === 'next' && {
        announcementBar: {
          id: 'next-docs',
          content: `These are the docs of the unreleased <code>main</code> branch. For the latest release, see <a href="${siteRoot}">the release docs</a>.`,
          backgroundColor: '#1e293b',
          textColor: '#e2e8f0',
          isCloseable: false,
        },
      }),
      navbar: {
        title: 'Linux MCPd',
        logo: {
          alt: 'mcpd penguin logo',
          src: `data:image/webp;base64,${navbarMark}`,
          width: 32,
          height: 32,
        },
        items: [
          {
            type: 'docSidebar',
            sidebarId: 'tutorialSidebar',
            position: 'left',
            label: 'Documentation',
          },
          {
            type: 'dropdown',
            label: 'How it works',
            position: 'left',
            items: [
              {
                type: 'doc',
                docId: 'examples/debugging-cases',
                label: '50 debugging cases and videos',
              },
            ],
          },
          {
            type: 'dropdown',
            label: 'Integrations',
            position: 'left',
            items: [
              {
                type: 'doc',
                docId: 'integrations/grafana-oncall/index',
                label: 'Grafana OnCall',
              },
              {
                type: 'doc',
                docId: 'integrations/grafana-oncall/test-reports/index',
                label: 'Test reports',
              },
            ],
          },
          // Search sits left of the version switcher: right-hand items
          // render in this order.
          {
            type: 'search',
            position: 'right',
          },
          {
            type: 'custom-versionSwitcher',
            position: 'right',
          },
          {
            href: 'https://github.com/nucleusv/linux-mcp-daemon',
            label: 'GitHub',
            position: 'right',
          },
        ],
      },
      footer: {
        style: 'light',
        copyright: `Copyright © ${new Date().getFullYear()} NucleusV. Built with Docusaurus.`,
      },
      prism: {
        theme: prismThemes.github,
        darkTheme: prismThemes.dracula,
      },
    }),
};

export default config;
