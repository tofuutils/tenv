import type {SidebarsConfig} from '@docusaurus/plugin-content-docs';

// This runs in Node.js - Don't use client-side code here (browser APIs, JSX...)

const sidebars: SidebarsConfig = {
  docsSidebar: [
    'about-the-project',
    'getting-started',
    'usage',
    'environment-variables',
    'version-files',
    'troubleshooting',
    'technical-details',
    'verifying-tenv-signatures',
    'contributing',
    'community',
    'license',
  ],
};

export default sidebars;
