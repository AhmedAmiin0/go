<p align="center"><a href="https://laravel.com" target="_blank"><img src="https://raw.githubusercontent.com/laravel/art/master/logo-lockup/5%20SVG/2%20CMYK/1%20Full%20Color/laravel-logolockup-cmyk-red.svg" width="400" alt="Laravel Logo"></a></p>

## About Laravel

Laravel for Go is a web application framework. Every web application needs routing, middleware, sessions, cookies, error pages, and tests. Laravel provides them, so you can spend your time on what your application does. This repository is the application skeleton that new applications start from, set up with [Inertia](../go-framework/docs/inertia.md), React, TypeScript, Tailwind, and [Vite Plus](https://viteplus.dev/).

Laravel handles the work that most web applications share, such as:

- [Routing](../go-framework/docs/routing.md) to handlers that return a response, with [middleware](../go-framework/docs/middleware.md) for routes and groups.
- [Requests](../go-framework/docs/requests.md) that read a query string, a form, a JSON body, and uploaded files through one set of methods.
- [Sessions](../go-framework/docs/session.md) and [encrypted cookies](../go-framework/docs/cookies.md), with [CSRF protection](../go-framework/docs/csrf.md).
- [Signed URLs](../go-framework/docs/urls.md#signed-urls) for links that must work without signing in.
- [Error pages](../go-framework/docs/errors.md) and [structured logs](../go-framework/docs/logging.md) with a request ID on every line.
- A [database layer](../go-framework/docs/database.md) with a [query builder](../go-framework/docs/queries.md), [models](../go-framework/docs/models.md), [migrations](../go-framework/docs/migrations.md), [seeders](../go-framework/docs/seeding.md), and [model factories](../go-framework/docs/factories.md), plus a [cache](../go-framework/docs/cache.md), [rate limiting](../go-framework/docs/rate-limiting.md), and [queues](../go-framework/docs/queues.md).
- [Validation](../go-framework/docs/validation.md) with Laravel's rules and messages, and [Inertia pages](../go-framework/docs/inertia.md) with server-side rendering.
- A [test client](../go-framework/docs/testing.md) that sends requests through your whole application without a server.

Laravel is built on Go's `net/http` package, so the handlers and middleware that other Go libraries provide work in your application.

## Getting started

Install Go 1.27 or later and Node.js 22.18 or later. For now, the skeleton depends on the framework through a sibling path. Follow the [workspace setup](https://github.com/laravel/omega-workspace#setup) to clone the projects together, then run these commands from this directory:

```bash
go run . key:generate
go run . migrate
npm install
npm run dev
```

`key:generate` creates your `.env` file from `.env.example` and sets its encryption key. The application uses PostgreSQL: `migrate` creates the `laravel` database that `DATABASE_URL` names, if you agree, and runs the migrations in `database/migrations`. Your application is now running at `http://127.0.0.1:8000`. `npm run dev` runs Vite's development server, a [queue worker](../go-framework/docs/queues.md#running-the-worker), and the [scheduler](../go-framework/docs/scheduling.md#running-the-scheduler-locally) alongside your application, restarts them when a `.go` file or `.env` changes, regenerates your [views](../go-framework/docs/views.md) in `resources/views` as you save them, and reloads the page in your browser. The [installation guide](../go-framework/docs/installation.md) covers the commands, your `.env` file, and running your application in production.

Run the tests with Go's test runner. Each test runs against a copy of a test database, `laravel_test_1`, `laravel_test_2`, and so on, which the tests create when they're missing and rebuild from your migrations when your code changes, so PostgreSQL must be running:

```bash
go test ./...
```

## Learning Laravel

The [Laravel documentation](../go-framework/docs/README.md) covers each part of the framework, with examples from real applications. If you're new to Laravel, start with [Installation](../go-framework/docs/installation.md) and [Directory structure](../go-framework/docs/structure.md), then build your first pages with [Routing](../go-framework/docs/routing.md) and [Handlers](../go-framework/docs/handlers.md).

## Contributing

Thank you for considering contributing to Laravel! You can find the contribution guide in the [Laravel documentation](https://laravel.com/docs/contributions).
