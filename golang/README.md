Golang Todo REST API

This small service implements a RESTful API for managing todo items.

Endpoints

- GET /todos - list all todos
- POST /todos - create a todo (JSON: {"title":"..."})
- GET /todos/{id} - get a single todo
- PUT/PATCH /todos/{id} - update fields ({"title":"..","completed":true})
- DELETE /todos/{id} - delete a todo

Run

Build and run:

```sh
cd golang
go run .
```

Tests

```sh
cd golang
go test ./...
```

Persistence

The server will persist todos in `todos.json` in the same folder. You can remove or move the file to reset state.
