# Module 1: Go Fundamentals

## Key Concepts

- Types, variables, zero values
- Functions, multiple return values
- Error handling (`if err != nil`)
- Structs and methods
- Interfaces (implicit satisfaction)
- Packages and visibility (uppercase = exported)
- Pointers (`*T` and `&t`)

## TypeScript → Go Mental Model

| TypeScript | Go |
|---|---|
| `let x: number = 5` | `x := 5` |
| `interface{}` | `type X struct{}` |
| `implements` | Implicit (just have the methods) |
| `try/catch` | `if err != nil { return err }` |
| `class` | Struct + methods |
| `private/public` | lowercase/Uppercase |
| `undefined` | Zero value (`0`, `""`, `nil`, `false`) |
| `Record<string,T>` | `map[string]T` |
| `T[]` | `[]T` |
| `async/await` | Goroutines (Module 2) |

## Exercises

1. **Hello Module** (`exercises/01-hello/`) — Create a Go module, build static binary, run in scratch container
2. **Config Struct** (`exercises/02-config/`) — Define proxy config struct, parse from YAML
3. **Error Handling** (`exercises/03-errors/`) — Read file, handle not-found vs parse-error differently
4. **Interfaces** (`exercises/04-interfaces/`) — Define `CredentialInjector` interface, implement for bearer + api-key

## Run

```bash
cd exercises/01-hello
go run main.go
```
