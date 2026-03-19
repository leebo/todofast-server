# TodoFast Server

Backend for TodoFast - A modern todo app with real-time sync and collaboration.

## Tech Stack

- **Language**: Go 1.22
- **Database**: PostgreSQL 15
- **Auth**: JWT
- **Real-time**: WebSocket

## Quick Start

```bash
make run
```

## API Endpoints

### Auth
- `POST /api/auth/register` - Register user
- `POST /api/auth/login` - Login user
- `POST /api/auth/refresh` - Refresh token

### Tasks
- `GET /api/tasks` - List tasks
- `POST /api/tasks` - Create task
- `PUT /api/tasks/:id` - Update task
- `DELETE /api/tasks/:id` - Delete task

### Categories
- `GET /api/categories` - List categories
- `POST /api/categories` - Create category
- `PUT /api/categories/:id` - Update category
- `DELETE /api/categories/:id` - Delete category

## License

MIT
