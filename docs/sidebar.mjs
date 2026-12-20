import config from './config.mjs';

const apiReference = {
  label: 'API Reference',
  items: [
    { label: 'app', link: '/api/app' },
    { label: 'config', link: '/api/config' },
    { label: 'domain', link: '/api/domain' },
    { label: 'dungeon', link: '/api/dungeon' },
    { label: 'errors', link: '/api/errors' },
    { label: 'sacred_texts', link: '/api/sacred_texts' },
    { label: 'ui', link: '/api/ui' },
    { label: 'utils', link: '/api/utils' },
    { label: 'workflow', link: '/api/workflow' },
    {
      label: 'Adapters',
      items: [],
    },
  ],
};

const sidebar = [
  { label: 'pomquest', link: '/' },
  { label: 'Install', link: '/install' },
  { label: 'Commands', items: [
    { label: 'pomquest', link: '/commands/pomquest' },
    { label: 'completion', link: '/commands/completion' },
    {
      label: 'config',
      items: [
        { label: 'config', link: '/commands/config' },
        { label: 'config init', link: '/commands/config-init' },
      ],
    },

  ] },
  { label: 'Configuration', link: '/configuration' },
];

const isProduction = process.env.NODE_ENV === 'production';
if (!isProduction) {
  sidebar.push(apiReference);
}

export default sidebar;
