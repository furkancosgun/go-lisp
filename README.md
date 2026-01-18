# Go Lisp Interpreter 🚀

A high-performance, robust Lisp interpreter engineered in Go. This isn't just a project; it's a testament to **Vibe Coding**—where intuition meets raw execution power. ✨

---

## 💎 Why This Interpreter?

While most hobby interpreters break under pressure, this engine has been battle-tested against extreme scenarios:

* **Deep Recursion**: Full **Tail-Call Optimization (TCO)**. Handles 5000+ recursive calls without breaking a sweat or blowing the stack.
* **Lexical Integrity**: Perfect scope isolation. Closures remember exactly where they were born, enabling complex functional patterns.
* **Macro Power**: A robust `defmacro` system that allows the language to rewrite itself at runtime.
* **Data Torture Tested**: Seamlessly handles deeply nested structures, such as Vectors inside HashMaps inside Lists.

---

## ✨ Features

### 🛠️ The Core Engine

* **Advanced REPL**: Syntax highlighting, command history, and multi-line editing support.
* **Error Recovery**: Robust `try-catch` mechanism that ensures environment integrity even after runtime errors.
* **Meta-Programming**: First-class support for `eval`, `apply`, and macros.

### 📚 Standard Library (Built-ins)

* **Math**: `+`, `-`, `*`, `/`, `mod`, `pow`, `abs`, `sqrt`, `exp`, `ln`, `sin`, `cos`, `tan`, `round`, `random`.
* **Logic**: `and`, `or`, `not`, `=`, `>`, `<`, `true`, `false`.
* **Strings**:
* *Basic*: `str-length`, `str-concat`, `substring`, `to-upper`, `to-lower`.
* *Manip*: `str-split`, `str-join`, `str-replace`, `str-trim`.
* *Check*: `str-index`, `str-contains?`, `str-prefix?`, `str-suffix?`, `str-equal?`.


* **Collections**:
* **Lists**: `car`, `cdr`, `cadr`, `cons`, `list`, `map`, `filter`, `reduce`, `append`, `reverse`.
* **Vectors**: `vector`, `vector-get`, `vector-set!`.
* **Maps**: `hash-map`, `make-hash`, `map-get`, `map-set!`, `hash-keys`.


* **System & OS**: `time`, `exec`, `sleep`, `exit`, `env`, `getenv`, `setenv`, `http-get/post/put/delete`.

---

## 🚀 Installation

```bash
git clone https://github.com/furkancosgun/go-lisp.git
cd go-lisp
go mod tidy
go build -o lisp cmd/go-lisp/main.go

```

---

## 🕹️ Usage

### Interactive Mode (The Vibe REPL)

```bash
./lisp

```

```lisp
lisp> (str-split "vibe,coding,go,lisp" ",")
=> ("vibe" "coding" "go" "lisp")

lisp> (defmacro unless (condition body) (list (quote if) condition (quote false) body))
lisp> (unless (> 1 5) "Logic is sound!")
=> "Logic is sound!"

lisp> (begin
        (define fact (lambda (n) (if (< n 2) 1 (* n (fact (- n 1))))))
        (fact 5))
=> 120

```

### Script Execution

```bash
./lisp examples/complex_math.lisp

```

---

## 🧪 Testing

We take stability seriously. Our test suite covers everything from Y-Combinators and mutual recursion to stress-testing memory management.

```bash
# Run all tests with cache cleared for true results
go clean -testcache
go test -v ./pkg/...

```

*Current Performance: ~400+ complex test cases passed in under 0.9s.*

---

## 🌊 Vibe Check

This project is built on three pillars:

1. **Flow**: Features aren't just added; they are integrated to maintain the "Lisp Zen".
2. **Aesthetics**: Clean Go code, intuitive Lisp syntax, and a delightful REPL experience.
3. **Speed**: Highly optimized environment lookups and execution loops for rapid-fire performance.

---

Happy Hacking! 💻
