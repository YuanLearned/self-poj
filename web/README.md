# Web Frontend

AI Chat Application frontend built with React 19, TypeScript 6, Vite 8, Ant Design 6, and Tailwind CSS 4.

## Tech Stack

| Technology | Version | Purpose |
|-----------|---------|---------|
| React | 19 | UI framework |
| TypeScript | 6 | Type safety |
| Vite | 8 | Build tool / dev server |
| Ant Design | 6 | UI component library |
| Tailwind CSS | 4 | Utility-first CSS |
| React Router | 7 | Client-side routing |
| Axios | 1 | HTTP client |
| react-markdown | 10 | Markdown rendering |
| rehype-highlight | 7 | Syntax highlighting |
| Lucide React | 1 | Icon library |

## Project Structure

```
web/
├── src/
│   ├── api/                 # API client modules
│   │   ├── client.ts        # Axios instance with base config
│   │   ├── users.ts         # User API
│   │   ├── products.ts      # Product API
│   │   ├── apikeys.ts       # API Key API
│   │   ├── models.ts        # Model API
│   │   ├── conversations.ts # Conversation API
│   │   ├── dashboard.ts     # Dashboard API
│   │   ├── logs.ts          # Logs API
│   │   └── health.ts        # Health check API
│   ├── components/          # Reusable components
│   │   ├── Layout/          # App layout (Header, Sidebar)
│   │   ├── ChatBox/         # Chat interface components
│   │   └── ui/              # Base UI components (card, dialog, etc.)
│   ├── pages/               # Page components
│   │   ├── Dashboard/       # Dashboard statistics
│   │   ├── Users/           # User management
│   │   ├── Products/        # Product management
│   │   ├── APIKeys/         # API key management
│   │   ├── Models/          # AI model configuration
│   │   ├── Conversations/   # Chat conversations
│   │   └── Logs/            # Log viewer
│   ├── context/             # React context (AppContext)
│   ├── types/               # TypeScript type definitions
│   ├── lib/                 # Utility functions
│   ├── App.tsx              # Root component
│   ├── main.tsx             # Entry point
│   └── index.css            # Global styles (Tailwind)
├── public/                  # Static assets
├── dist/                    # Build output
├── vite.config.ts           # Vite configuration
├── tsconfig.json            # TypeScript configuration
├── eslint.config.js         # ESLint configuration
└── package.json
```

## Quick Start

```bash
# Install dependencies
pnpm install

# Start dev server (port 5173)
pnpm dev

# Build for production
pnpm build

# Preview production build
pnpm preview

# Lint
pnpm lint
```

## API Configuration

The API client (`src/api/client.ts`) uses Axios with:
- Base URL: `/api/v1`
- Timeout: 10 seconds
- Automatic JSON serialization

Update the Vite proxy in `vite.config.ts` to point to your backend:

```typescript
export default defineConfig({
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
    },
  },
})
```

## Pages

| Route | Component | Description |
|-------|-----------|-------------|
| `/` | Dashboard | Overview statistics |
| `/users` | UserManagement | CRUD user management |
| `/products` | ProductManagement | CRUD product management |
| `/apikeys` | APIKeyManagement | API key configuration |
| `/models` | ModelManagement | AI model configuration |
| `/conversations` | ConversationList | Conversation list |
| `/conversations/:id` | ConversationChat | Chat interface |
| `/logs` | LogViewer | HTTP/Error log viewer |

## Development

### Adding a new API module

1. Create `src/api/newmodule.ts`
2. Import `apiClient` from `./client`
3. Export typed functions

```typescript
import apiClient from './client';
import type { Entity } from '@/types';

export async function fetchEntities(): Promise<Entity[]> {
  const { data } = await apiClient.get('/entities');
  return data.data;
}
```

### Adding a new page

1. Create `src/pages/NewPage/NewPage.tsx`
2. Add types to `src/types/index.ts` if needed
3. Add API functions to `src/api/` if needed
4. Add route in `App.tsx`

## Dependencies

### Runtime
- `antd` + `@ant-design/icons` - UI components
- `react` + `react-dom` - Core React
- `react-router` - Routing
- `axios` - HTTP client
- `react-markdown` + `rehype-highlight` - Markdown rendering
- `@radix-ui/react-dialog` + `@radix-ui/react-label` - Accessible primitives
- `tailwind-merge` + `clsx` - CSS class utilities
- `lucide-react` - Icons

### Dev
- `vite` + `@vitejs/plugin-react` - Build tool
- `typescript` - Type checking
- `tailwindcss` + `@tailwindcss/vite` - Styles
- `eslint` + plugins - Linting
