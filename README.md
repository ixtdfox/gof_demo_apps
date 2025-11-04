# GoF Demo Apps: Without Patterns vs With Patterns

Two small Go applications to demonstrate evolution from ad-hoc code to GoF patterns.

## 1) app_without_patterns
Single-file demo with if-else logic, flags, and manual orchestration.

```bash
cd app_without_patterns
go run .
```

## 2) app_with_patterns
Modular demo using Factory (pizza), Decorator (toppings), Strategy (payment), Facade (order process), Singleton (logger).

```bash
cd app_with_patterns
go run ./cmd
```
