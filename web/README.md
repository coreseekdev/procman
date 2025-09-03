# Procman Web Interface

This is the React-based web interface for Procman.

## Prerequisites

- Node.js 16+ 
- npm or yarn

## Installation

```bash
cd web
npm install
```

## Development

```bash
npm start
```

The app will be available at http://localhost:3000

## Build

```bash
npm run build
```

The built files will be in the `web/dist` directory.

## Features

- Dashboard with process overview
- Process management (start/stop/restart)
- Real-time terminal sessions
- Log viewing with auto-refresh
- WebSocket real-time updates
- Responsive design

## Project Structure

```
web/
├── public/          # Static files
├── src/
│   ├── components/   # React components
│   ├── contexts/     # React contexts
│   ├── pages/        # Page components
│   ├── types/        # TypeScript types
│   ├── utils/        # Utility functions
│   └── assets/       # Images, CSS, etc.
└── package.json
```