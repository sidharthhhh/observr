# Observer Dashboard

Modern React dashboard for the Observer API observability platform.

## Features

- ✅ **React 18** + **TypeScript** + **Vite**
- ✅ **Tailwind CSS** for styling
- ✅ **Zustand** for state management
- ✅ **React Query** for data fetching
- ✅ **React Router** for navigation
- ✅ **react-hot-toast** for notifications
- ✅ **Dark Mode** support
- ✅ **Auto-refresh** with configurable interval
- ✅ **Skeleton Loading** states
- ✅ **Modular Architecture** - each feature is a separate module

## Tech Stack

| Library | Purpose |
|---------|---------|
| React 18 | UI framework |
| TypeScript | Type safety |
| Vite | Build tool |
| Tailwind CSS | Styling |
| Zustand | State management (lightweight, devtools) |
| React Query | Server state & caching |
| React Router | Client-side routing |
| react-hot-toast | Toast notifications |
| Recharts | Charts (future) |
| Lucide React | Icons |

## Project Structure

```
frontend/
├── src/
│   ├── api/
│   │   └── client.ts           # API client (axios)
│   ├── components/
│   │   ├── ui/                 # Reusable UI components
│   │   │   ├── Card.tsx
│   │   │   ├── Button.tsx
│   │   │   ├── Skeleton.tsx
│   │   │   └── Badge.tsx
│   │   ├── Layout.tsx          # Main layout
│   │   ├── MetricCard.tsx      # Metric display card
│   │   ├── TimeRangePicker.tsx # Time range selector
│   │   └── RefreshButton.tsx   # Manual/auto refresh
│   ├── stores/
│   │   ├── timeRangeStore.ts   # Time range state
│   │   └── uiStore.ts          # UI state (dark mode, etc.)
│   ├── types/
│   │   └── api.ts              # TypeScript types
│   ├── views/
│   │   ├── OverviewView.tsx    # Global metrics
│   │   ├── ServicesView.tsx    # Service-level metrics
│   │   ├── RoutesView.tsx      # Route-level metrics
│   │   └── SlowAPIsView.tsx    # Slowest endpoints
│   ├── App.tsx                 # Main app component
│   ├── main.tsx                # Entry point
│   └── index.css               # Global styles
├── index.html
├── package.json
├── tsconfig.json
├── vite.config.ts
└── tailwind.config.js
```

## Getting Started

### Install Dependencies

```bash
npm install
```

### Development

```bash
npm run dev
```

Dashboard will be available at `http://localhost:3000`

### Build for Production

```bash
npm run build
```

### Preview Production Build

```bash
npm run preview
```

## Features

### Modular Architecture

Each feature is a **separate module** for easy debugging:
- **API Client**: Centralized in `api/client.ts`
- **Stores**: Separate Zustand stores for each concern
- **Views**: Each page is a separate component
- **UI Components**: Reusable, composable components

### State Management with Zustand

**Time Range Store** (`timeRangeStore.ts`):
- Global time range state
- Preset shortcuts (1h, 6h, 24h, 7d)
- Auto-refresh support

**UI Store** (`uiStore.ts`):
- Dark mode toggle (persisted to localStorage)
- Auto-refresh settings
- Sidebar collapse state

### Data Fetching with React Query

- Automatic caching
- Background refetching
- Loading states
- Error handling
- Optimistic updates

### Toast Notifications

Using `react-hot-toast` for user feedback:
- Success messages
- Error alerts
- Auto-dismiss
- Dark mode support

### Skeleton Loading

Dedicated skeleton components for loading states:
- `CardSkeleton`
- `TableRowSkeleton`
- `MetricCardSkeleton`

Never show blank screens!

### Dark Mode

- Toggle button in sidebar
- Persisted to localStorage
- CSS variables for theming
- Smooth transitions

### Auto-Refresh

- Configurable interval (default: 30s)
- Toggle on/off
- Persisted preference
- Refreshes time range automatically

## API Integration

The frontend proxies API requests through Vite:

```typescript
// vite.config.ts
proxy: {
  '/api': {
    target: 'http://localhost:8081',
    changeOrigin: true,
  },
}
```

All API calls go through the centralized client:

```typescript
import { api } from '@/api/client';

// Usage
const data = await api.getOverview({ start, end });
```

## Component Examples

### Using Stores

```tsx
import { useTimeRangeStore } from '@/stores/timeRangeStore';

function MyComponent() {
  const { start, end, setPreset } = useTimeRangeStore();
  
  return (
    <button onClick={() => setPreset('1h')}>
      Last Hour
    </button>
  );
}
```

### Using React Query

```tsx
import { useQuery } from '@tanstack/react-query';
import { api } from '@/api/client';

function MyComponent() {
  const { data, isLoading, error } = useQuery({
    queryKey: ['overview', start, end],
    queryFn: () => api.getOverview({ start, end }),
    refetchInterval: 30000,
  });
  
  if (isLoading) return <Skeleton />;
  if (error) return <div>Error!</div>;
  
  return <div>{data.total_requests}</div>;
}
```

### Toast Notifications

```tsx
import toast from 'react-hot-toast';

toast.success('Data refreshed!');
toast.error('Failed to load metrics');
```

## Debugging

### Zustand DevTools

All stores have devtools integration:
- Time travel debugging
- Action logging
- State inspection

### React Query DevTools

Add devtools in development:

```tsx
import { ReactQueryDevtools } from '@tanstack/react-query-devtools';

<ReactQueryDevtools initialIsOpen={false} />
```

## Performance

- **Code Splitting**: Automatic with Vite
- **Lazy Loading**: Route-based splitting ready
- **Memoization**: React Query caching
- **Optimized Re-renders**: Zustand selectors

## Future Enhancements

- [ ] Charts (Recharts integration)
- [ ] Export to CSV/PDF
- [ ] Custom date range picker
- [ ] Service/route filtering
- [ ] Real-time updates (WebSocket)
- [ ] Alert configuration
- [ ] User preferences
- [ ] Mobile responsive improvements

## License

MIT
