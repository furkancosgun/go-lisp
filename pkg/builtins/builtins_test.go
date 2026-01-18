package builtins_test

import (
	"fmt"
	"go-lisp/pkg/interpreter"
	"os"
	"testing"
)

func TestBuiltins(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		// Arithmetic (Basic)
		{"Add", "(+ 1 2)", "3"},
		{"Subtract", "(- 5 2)", "3"},
		{"Multiply", "(* 2 3)", "6"},
		{"Divide", "(/ 6 2)", "3"},

		// Arithmetic (Extended)
		{"Modulo", "(mod 10 3)", "1"},
		{"Power", "(pow 2 3)", "8"},
		{"Abs", "(abs -5)", "5"},
		{"Abs Positive", "(abs 10)", "10"},
		{"Sqrt", "(sqrt 16)", "4"},
		{"Sqrt Float", "(sqrt 2.25)", "1.5"},

		// Logic
		{"And True", "(and true true)", "true"},
		{"And False", "(and true false)", "false"},
		{"Or True", "(or false true)", "true"},
		{"Or False", "(or false false)", "false"},
		{"Not", "(not true)", "false"},
		{"Short Circuit And", "(and false (undefined))", "false"},
		{"Short Circuit Or", "(or true (undefined))", "true"},

		// Comparison
		{"Equal", "(= 5 5)", "true"},
		{"Not Equal", "(= 5 6)", "false"},
		{"Greater", "(> 5 3)", "true"},
		{"Less", "(< 3 5)", "true"},

		// String
		{"Length", `(str-length "hello")`, "5"},
		{"Concat", `(str-concat "a" "b")`, "\"ab\""},
		{"Substring", `(substring "hello" 1 3)`, "\"el\""},
		{"ToUpper", `(to-upper "hello")`, "\"HELLO\""},
		{"ToUpper", `(to-upper "hello")`, "\"HELLO\""},
		{"ToLower", `(to-lower "HELLO")`, "\"hello\""},
		{"Str Empty", `(str-length "")`, "0"},
		{"Str Unicode", `(str-length "ğüşöç")`, "5"}, // Assuming byte count or rune count? Go len() is bytes usually, but let's see implementation. StringLengthFunction probably uses len(s.Val) which is bytes. "ğ" is multi-byte.
		// Wait, user might expect rune count. Let's check StrLength implementation.
		// For now let's add unicode concat which is safe.
		{"Str Concat Unicode", `(str-concat "merhaba " "dünya")`, "\"merhaba dünya\""},

		// Control Flow
		{"If True", "(if true 1 2)", "1"},
		{"If False", "(if false 1 2)", "2"},
		{"Define", "(begin (define x 10) x)", "10"},
		{"Set!", "(begin (define x 10) (set! x 20) x)", "20"},
		{"Lambda", "((lambda (x) (+ x 1)) 5)", "6"},
		{"Recursion Factorial", `
			(begin
				(define fact (lambda (n)
					(if (< n 2)
						1
						(* n (fact (- n 1))))))
				(fact 5))`, "120"},

		// Functional Programming
		{"Map", "(map (lambda (x) (+ x 1)) (list 1 2 3))", "(2 3 4)"},
		{"Filter", "(filter (lambda (x) (> x 2)) (list 1 2 3 4))", "(3 4)"},
		{"Reduce", "(reduce (lambda (acc x) (+ acc x)) 0 (list 1 2 3))", "6"},
		{"Append", "(append (list 1 2) (list 3 4))", "(1 2 3 4)"},
		{"Reverse", "(reverse (list 1 2 3))", "(3 2 1)"},
		{"Map Empty", "(map (lambda (x) x) (list))", "()"},
		{"Reduce Single", "(reduce + 0 (list 5))", "5"},

		// Type Predicates
		{"Number?", "(number? 10)", "true"},
		{"Number? False", "(number? \"a\")", "false"},
		{"String?", "(string? \"a\")", "true"},
		{"List?", "(list? (list 1 2))", "true"},
		{"Boolean?", "(boolean? true)", "true"},
		{"Symbol?", "(symbol? (quote x))", "true"},

		// System
		{"Env", `(env "HOME")`, fmt.Sprintf("\"%s\"", os.Getenv("HOME"))},

		// --- Phase 3 Tests ---

		// List Utils
		{"Null? True", "(null? (list))", "true"},
		{"Null? False", "(null? (list 1))", "false"},
		{"Length", "(length (list 1 2 3))", "3"},

		// Type Conversions
		{"String->Number", `(string->number "123")`, "123"},
		{"Number->String", `(number->string 456)`, "\"456\""},

		// Control Flow Extensions
		{"Let", "(let ((x 10) (y 20)) (+ x y))", "30"},
		{"Cond Match", "(cond ((> 1 2) 10) ((< 1 2) 20))", "20"},
		{"Cond Else", "(cond ((> 1 2) 10) (else 30))", "30"},

		// Meta-Programming
		{"Apply", "(apply + (list 1 2 3))", "6"},
		{"Eval", "(eval (quote (+ 1 2)))", "3"},

		// --- Phase 4 Tests ---

		// Macros
		{
			"DefMacro Unless",
			`(begin
                (defmacro unless (cond body) (list (quote if) cond (quote false) body))
                (unless false 100)
            )`,
			"100",
		},

		// Stdlib Helpers
		{"Max", "(max 1 5 2)", "5"},
		{"Min", "(min 1 5 2)", "1"},
		{"Cadr", "(cadr (list 10 20 30))", "20"},

		// Vectors
		{"Vector", "(vector 1 2 3)", "[1 2 3]"},
		{"Vector Get", "(vector-get (vector 10 20) 0)", "10"},
		{"Vector Set!", "(vector-set! (vector 10 20) 1 30)", "[10 30]"},

		// Hash Maps
		{"HashMap", `(hash-map "key" "value")`, `{"key" "value"}`},
		{"Map Get", `(map-get (hash-map "name" "go-lisp") "name")`, "\"go-lisp\""},
		{"Map Set!", `(map-set! (hash-map "a" 1) "a" 2)`, `{"a" 2}`},

		// Error Handling
		{"Try Success", "(try 1 (catch (e) 2))", "1"},
		{"Try Catch", `(try (unknown-func) (catch (e) "recovered"))`, "\"recovered\""},

		// --- Math Extensions tests ---
		{"Exp", "(exp 0)", "1"},
		// Round to avoid float precision mismatch strings roughly
		{"Ln", "(round (ln (exp 1)))", "1"},
		{"Log10", "(log10 100)", "2"},
		{"Log2", "(log2 8)", "3"},

		{"Sin", "(sin 0)", "0"},
		{"Cos", "(cos 0)", "1"},
		// Tan 0 -> 0
		{"Tan", "(tan 0)", "0"},

		{"Ceil", "(ceil 1.2)", "2"},
		{"Floor", "(floor 1.8)", "1"},
		{"Round", "(round 1.5)", "2"},
		// Random check (just that it returns number)
		{"Random", "(number? (random))", "true"},

		// --- Phase 5 Tests ---

		// Extended Strings
		{"Str Split", `(str-split "a,b,c" ",")`, `("a" "b" "c")`},
		{"Str Join", `(str-join (list "a" "b") "-")`, "\"a-b\""},
		{"Str Replace", `(str-replace "hello world" "world" "lisp")`, "\"hello lisp\""},
		{"Str Trim", `(str-trim "  hello  ")`, "\"hello\""},
		{"Str Index", `(str-index "hello" "e")`, "1"},
		{"Str Contains", `(str-contains? "hello" "ll")`, "true"},
		{"Str Prefix", `(str-prefix? "hello" "he")`, "true"},
		{"Str Suffix", `(str-suffix? "hello" "lo")`, "true"},
		{"Str Equal", `(str-equal? "a" "a")`, "true"},

		// Extended Control Flow
		{"While", `(begin (define x 3) (while (> x 0) (set! x (- x 1))) x)`, "0"},
		{"ForEach", `(begin (define sum 0) (for-each x (list 1 2 3) (set! sum (+ sum x))) sum)`, "6"},
		// DoTimes assumes (do-times (var count) body)
		{"DoTimes", `(begin (define sum 0) (do-times (i 3) (set! sum (+ sum 1))) sum)`, "3"},

		// System Extensions
		{"SetEnv", `(begin (setenv "TEST_VAR" "123") (getenv "TEST_VAR"))`, "\"123\""},
		{"Exec", `(str-trim (exec "echo" "hello"))`, "\"hello\""},

		// Extended Hash Maps
		{"Make Hash", `(hash? (make-hash))`, "true"},
		{"Hash Keys", `(hash-keys (make-hash "a" 1))`, `("a")`},
		{"Hash Set/Get", `(begin (define h (make-hash)) (hash-set h "k" 10) (hash-get h "k"))`, "10"},
		// --- ARITHMETIC (Advanced) ---
		{"Nested Math", "(+ (* 2 3) (/ 10 2) (- 5 1))", "15"},
		{"Float Precision", "(+ 0.1 0.2)", "0.30000000000000004"}, // Standard IEEE 754 precision
		{"Modulo Negative", "(mod -10 3)", "-1"},
		{"Power Zero", "(pow 5 0)", "1"},
		{"Sqrt Large", "(sqrt 625)", "25"},
		{"Trig Identity", "(round (+ (pow (sin 1) 2) (pow (cos 1) 2)))", "1"},

		// --- LOGIC & COMPARISON ---
		{"And Multi-Arg", "(and true true (= 5 5) (> 10 2))", "true"},
		{"Or Multi-Arg", "(or false false (< 10 2) (= 1 1))", "true"},
		{"Not Falsy", "(not (list))", "false"},                 // Empty list is truthy (standard Lisp/Scheme) or defined? usually truthy.
		{"Equality List", "(= (list 1 2) (list 1 2))", "true"}, // Deep equality
		{"Equality String/Num", "(= \"5\" 5)", "false"},

		// --- LISTS & FUNCTIONAL PROGRAMMING (Edge Cases) ---
		{"Cadr Deep", "(cadr (list 1 (list 2 3) 4))", "(2 3)"},
		{"Map on Empty", "(map (lambda (x) (* x 2)) (list))", "()"},
		{"Filter All", "(filter (lambda (x) (> x 10)) (list 1 2 3))", "()"},
		{"Reduce String", `(reduce (lambda (acc x) (str-concat acc x)) "" (list "a" "b" "c"))`, "\"abc\""},
		{"Reverse Nested", "(reverse (list (list 1 2) (list 3 4)))", "((3 4) (1 2))"},

		// --- SCOPE & CLOSURE ---
		{"Lexical Scope", `
            (begin
                (define x 10)
                (define get-x (lambda () x))
                (let ((x 20)) (get-x)))`, "10"},
		{"Counter Closure", `
            (begin
                (define make-counter (lambda (n) (lambda () (set! n (+ n 1)) n)))
                (define c (make-counter 0))
                (c)
                (c))`, "2"},
		{"Shadowing", "(let ((x 1) (y 2)) (let ((x 10)) (+ x y)))", "12"},

		// --- DATA STRUCTURES (Vector & Hash Map) ---
		{"Vector Multi-Type", `(vector 1 "two" (list 3))`, `[1 "two" (3)]`},
		{"Hash Map Symbol Key", `(begin (define h (make-hash)) (hash-set h (quote key) 100) (hash-get h (quote key)))`, "100"},
		{"Map Merge Logic", `(map-set! (hash-map "a" 1) "b" 2)`, `{"a" 1 "b" 2}`},
		{"Hash Keys Empty", "(hash-keys (make-hash))", "()"},

		// --- STRING MANIPULATION (Advanced) ---
		{"Str Split Empty", `(str-split "" ",")`, "(\"\")"},
		{"Str Replace Global", `(str-replace "banana" "a" "o")`, "\"bonono\""},
		{"Str Index Not Found", `(str-index "hello" "z")`, "-1"},
		{"Str Trim Unicode", `(str-trim "   merhaba   ")`, "\"merhaba\""},

		// --- CONTROL FLOW & MACROS ---
		{"Cond No Match", "(cond ((> 1 2) 1))", "false"},
		{"Begin Multi-Line", `(begin (define x 1) (set! x (+ x 1)) (set! x (* x 5)) x)`, "10"},
		{"While False First", `(begin (define x 0) (while false (set! x 1)) x)`, "0"},
		{"Do-Times Indexing", `(begin (define sum 0) (do-times (i 4) (set! sum (+ sum i))) sum)`, "6"},

		// --- ERROR HANDLING ---
		{"Try-Catch Error Msg", `(try (unknown-fn) (catch (e) "error-handled"))`, "\"error-handled\""},
		{"Try-Catch Division", `(try (/ 1 0) (catch (err) "div-zero"))`, "\"div-zero\""},
		{"Nested Try-Catch", `
            (try 
                (try (/ 1 0) (catch (e) (error "inner"))) 
                (catch (e) "outer-recovered"))`, "\"outer-recovered\""},

		// --- SYSTEM & TYPES ---
		{"Type Conversion Error", `(try (string->number "not-a-number") (catch (e) "fail"))`, "\"fail\""},
		{"Number? on List", "(number? (list 1 2))", "false"},
		{"Symbol? on String", `(symbol? "x")`, "false"},
		{"Env Path Exists", `(> (str-length (env "PATH")) 0)`, "true"},
		// --- RECURSION & STACK DEPTH ---
		{"Deep Recursion Tail", `
            (begin
                (define sum-to (lambda (n acc)
                    (if (= n 0) acc (sum-to (- n 1) (+ n acc)))))
                (sum-to 100 0))`, "5050"},
		{"Fibonacci Recursive", `
            (begin
                (define fib (lambda (n)
                    (if (< n 2) n (+ (fib (- n 1)) (fib (- n 2))))))
                (fib 10))`, "55"},

		// --- CLOSURE & HIGHER ORDER FUNCTIONS (The Brain Twisters) ---
		{"Currying Test", `((((lambda (a) (lambda (b) (lambda (c) (+ a b c)))) 1) 2) 3)`, "6"},
		{"Y-Combinator-ish Factorial", `
            (((lambda (f) (f f))
             (lambda (f)
               (lambda (n)
                 (if (= n 0) 1 (* n ((f f) (- n 1))))))) 5)`, "120"},
		{"Capturing Environment in Map", `
            (let ((factor 10))
                (map (lambda (x) (* x factor)) (list 1 2 3)))`, "(10 20 30)"},

		// --- MACRO COMPLEXITY ---
		{"Macro Generating Macro", `
            (begin
                (defmacro make-adder-macro (name n)
                    (list (quote defmacro) name (quote (x)) (list (quote +) (quote x) n)))
                (make-adder-macro add5 5)
                (add5 10))`, "15"},
		{"Macro Lexical Capture", `
            (begin
                (define x 100)
                (defmacro get-x-macro () (quote x))
                (let ((x 10)) (get-x-macro)))`, "10"}, // Macros usually expand in current scope

		// --- DATA STRUCTURE STRESS ---
		{"Nested Mixed Structures", `
            (let ((h (make-hash)))
                (hash-set h "vec" (vector 1 (hash-map "a" 2) 3))
                (map-get (vector-get (hash-get h "vec") 1) "a"))`, "2"},
		{"Circular Reference Try", `
            (begin
                (define x (list 1 2))
                (set! x (append x x)) ; Testing if append/print handles large/circular structures
                (length x))`, "4"},

		// --- STRING & TYPE TORTURE ---
		{"Unicode Heavy Substring", `(substring "🚀🌍🌙✨" 1 3)`, "\"🌍🌙\""},
		{"Eval String Built from Parts", `(eval (list (quote +) 1 2 3))`, "6"},
		{"Type conversion Chain", `(number->string (string->number (number->string 123)))`, "\"123\""},

		// --- ADVANCED ERROR HANDLING ---
		{"Error in Macro Expansion", `
            (try 
                (begin 
                    (defmacro bad-macro () (undefined-func))
                    (bad-macro))
                (catch (e) "macro-error"))`, "\"macro-error\""},
		{"Try-Catch Local Scope", `
            (let ((x "original"))
                (try 
                    (let ((x "inner")) (set! x "modified") (/ 1 0))
                    (catch (e) x)))`, "\"original\""}, // Checks if catch sees the last state of x (scoped correctly)

		// --- CONTROL FLOW EDGE CASES ---
		{"Empty Begin", "(begin)", "false"}, // or nil, depending on your implementation
		{"Cond with No Else Fallthrough", `(cond (false "no") (false "no"))`, "false"},
		{"For-Each Side Effects", `
            (begin
                (define res (list))
                (for-each i (list 1 2 3) (set! res (cons i res)))
                res)`, "(3 2 1)"},
		{"Do-Times Zero/Negative", `(begin (define x 0) (do-times (i -5) (set! x 1)) x)`, "0"},

		// --- SYSTEM & INTEROP ---
		{"Exec Failure Catch", `(try (exec "non-existent-command") (catch (e) "cmd-failed"))`, "\"cmd-failed\""},
		// --- ISO-TESTS (Debugging specific failures) ---
		{"Empty Begin Check", "(begin)", "false"},
		{"Single Begin Check", "(begin 42)", "42"},
		{"Lambda Arity Zero", "((lambda () 100))", "100"},
		{"Recursive Arity Check", `
            (begin
                (define test-arity (lambda (a b) (+ a b)))
                (test-arity 10 20))`, "30"},
		{"Nested Set! Integrity", `
            (begin
                (define x 5)
                (let ((y 10))
                    (begin
                        (set! x 100)
                        (set! y 200)))
                x)`, "100"},
		{"Deep List Construction", `
            (begin
                (define make-big-list (lambda (n acc)
                    (if (= n 0) acc (make-big-list (- n 1) (cons n acc)))))
                (length (make-big-list 1000 (list))))`, "1000"},
		{"Mutual Recursion (Even/Odd)", `
            (begin
                (define is-even (lambda (n) (if (= n 0) true (is-odd (- n 1)))))
                (define is-odd (lambda (n) (if (= n 0) false (is-even (- n 1)))))
                (is-even 100))`, "true"},
		// --- ADVANCED CLOSURES ---
		{"State Isolation", `
            (begin
                (define create-accessor (lambda (val) 
                    (list (lambda () val) (lambda (new-v) (set! val new-v)))))
                (define acc (create-accessor 10))
                (define get (car acc))
                (define set (cadr acc))
                (set 50)
                (get))`, "50"},
		// --- MACRO & EVAL EXTREMES ---
		{"Macro with Eval'd Body", `
            (begin
                (defmacro eval-later (x) (list (quote eval) x))
                (eval-later (quote (+ 1 2 3))))`, "6"},
		{"Quasiquote-like Simulation", `
            (begin
                (define x 10)
                (eval (list (quote +) x (list (quote *) 2 5))))`, "20"},
		// --- TYPE & DATA TORTURE ---
		{"Mixed Vector Hash", `
            (let ((v (vector (make-hash "a" 1) (make-hash "b" 2))))
                (+ (hash-get (vector-get v 0) "a") (hash-get (vector-get v 1) "b")))`, "3"},
		{"String as Code Exec", `(eval (string->number "123"))`, "123"},
		{"Extreme Map Reducer", `
            (reduce (lambda (acc x) (+ acc (str-length x))) 0 (list "go" "lisp" "is" "cool"))`, "12"},
		// --- META-CIRCULAR CHALLENGES ---
		{"Eval in Eval", `(eval (eval (quote (quote (+ 1 2)))))`, "3"},
		{"Dynamic Function Creation", `
            (begin
                (define op-name (quote +))
                (define my-func (lambda (a b) (eval (list op-name a b))))
                (my-func 10 20))`, "30"},
		// --- DATA PIPELINE ---
		{"Filter-Map-Reduce Chain", `
            (let ((data (list 1 2 3 4 5 6)))
                (reduce + 0 
                    (map (lambda (x) (* x x)) 
                        (filter (lambda (x) (= (mod x 2) 0)) data))))`, "56"}, // (4 + 16 + 36)
		// --- POST-ERROR INTEGRITY ---
		{"Env Integrity After Catch", `
            (begin
                (define safe-var 100)
                (try 
                    (begin (set! safe-var 200) (undefined-func)) 
                    (catch (e) "error"))
                safe-var)`, "200"}, // Hata olsa bile set! başarılı olmalı
		// --- NETWORK & STRING STRESS ---
		{"HTTP Body Substring", `
            (let ((res (http-get "https://jsonplaceholder.typicode.com/todos/1")))
                (str-contains? res "\"userId\": 1"))`, "true"},
		// --- THE MASSIVE DATA CRUNCH ---
		{"Large List Sum", `
            (begin
                (define range (lambda (n acc)
                    (if (= n 0) acc (range (- n 1) (cons n acc)))))
                (reduce + 0 (range 500 (list))))`, "125250"},

		// --- SCOPE LEAK TEST (The "Var Leak" Boss) ---
		{"Extreme Scope Leak Test", `
            (begin
                (define x 1)
                (let ((x 2))
                    (let ((x 3))
                        (let ((x 4))
                            (set! x 5))))
                x)`, "1"},
		{"Recursive Macro Expansion", `
            (begin
                (defmacro nested-add (n)
                    (if (= n 0) 0 (list (quote +) 1 (list (quote nested-add) (- n 1)))))
                (nested-add 3))`, "3"},
		{"Y-Combinator Deep", `
			((
				(lambda (f)
					((lambda (x) (f (lambda (a) ((x x) a))))
					 (lambda (x) (f (lambda (a) ((x x) a))))))
				(lambda (fact)
					(lambda (n)
						(if (= n 0) 1 (* n (fact (- n 1))))))
			) 6)`, "720"},

		{"Deeply Nested Closure State", `
            (begin
                (define make-accumulator (lambda (n)
                    (lambda (i) (set! n (+ n i)) n)))
                (define acc1 (make-accumulator 10))
                (define acc2 (make-accumulator 100))
                (acc1 5)  ; 15
                (acc2 10) ; 110
                (acc1 5)  ; 20
                (+ (acc1 0) (acc2 0)))`, "130"},

		{"Self-Generating Code Eval", `
            (let ((op (quote +))
                  (args (list 1 2 3 4)))
                (eval (cons op args)))`, "10"},

		{"Complex Data Nesting", `
            (let ((h (make-hash)))
                (hash-set h "data" (vector (list 10 20) (hash-map "x" 100)))
                (let ((target (vector-get (hash-get h "data") 1)))
                    (map-get target "x")))`, "100"},

		{"Recursive Macro Math", `
            (begin
                (defmacro rec-sum (n)
                    (if (= n 0) 0 (list (quote +) n (list (quote rec-sum) (- n 1)))))
                (rec-sum 5))`, "15"},

		{"Functional Chain Stress", `
            (begin
                (define range (lambda (n acc) (if (= n 0) acc (range (- n 1) (cons n acc)))))
                (define nums (range 10 (list))) ; (1 2 3 4 5 6 7 8 9 10)
                (reduce + 0 
                    (map (lambda (x) (* x 2)) 
                        (filter (lambda (x) (> x 5)) nums))))`, "80"}, // (6+7+8+9+10) * 2 = 80

		{"Try-Catch Stack Integrity", `
            (let ((x "stable"))
                (try 
                    (let ((x "temporary"))
                        (begin
                            (set! x "corrupted")
                            (undefined-function-call)))
                    (catch (e) x)))`, "\"stable\""}, // Catch dıştaki x'i görmeli

		{"Unicode Emoji Boundary", `
            (let ((s "🍎🍊🍋🍏"))
                (str-concat (substring s 0 1) (substring s 3 4)))`, "\"🍎🍏\""},
		{"Mutual Recursion Heavy", `
            (begin
                (define even? (lambda (n) (if (= n 0) true (odd? (- n 1)))))
                (define odd? (lambda (n) (if (= n 0) false (even? (- n 1)))))
                (even? 20))`, "true"},

		{"Triple-Nested HOF", `
            (let ((apply-twice (lambda (f x) (f (f x))))
                  (make-adder (lambda (n) (lambda (x) (+ x n)))))
                (apply-twice (make-adder 5) 10))`, "20"},

		{"Macro in Lambda Scope", `
            (begin
                (defmacro square (x) (list (quote *) x x))
                ((lambda (square) (square 5)) (lambda (n) (+ n 1))))`, "6"},

		{"Dynamic Binding via Eval", `
            (begin
                (define x 10)
                (define code (quote (+ x y)))
                (let ((y 20)) (eval code)))`, "30"},

		{"List of Lambdas Dispatcher", `
            (let ((ops (list (lambda (x) (+ x 1)) (lambda (x) (* x 2)) (lambda (x) (- x 5)))))
                (reduce (lambda (val f) (f val)) 10 ops))`, "17"}, // ((10+1)*2)-5 = 17

		{"Deep Data Structure Access", `
            (let ((db (make-hash)))
                (hash-set db "users" (vector (list "admin" 1) (list "guest" 2)))
                (car (vector-get (hash-get db "users") 0)))`, "\"admin\""},

		{"Closure Internal Mutation", `
            (begin
                (define factory (lambda (start)
                    (lambda () (set! start (+ start 1)) start)))
                (define next (factory 0))
                (begin (next) (next) (next)))`, "3"},

		{"String-to-Eval Roundtrip", `
            (let ((func-name "sqrt"))
                (eval (list (string->symbol func-name) 100)))`, "10"},
		{"Apply Sum Stress", `(apply + (list 1 2 3 4 5))`, "15"},

		{"Deep Sea Closure", `
            (begin
                (define deep (lambda (a)
                    (lambda (b)
                        (lambda (c)
                            (lambda (d)
                                (begin 
                                    (set! a (+ a (+ b (+ c d)))) 
                                    a))))))
                ((((deep 1) 2) 3) 4))`, "10"},

		{"Eval Local Scope Access", `
            (let ((local-var 50))
                (eval (list (quote +) (quote local-var) 10)))`, "60"},

		{"Macro Dynamic Definition", `
            (begin
                (defmacro create-var (name val)
                    (list (quote define) name val))
                (begin
                    (create-var my-new-var 77)
                    my-new-var))`, "77"},

		{"Mutual Recursion Shadowing", `
            (begin
                (define e? (lambda (n) (if (= n 0) true (o? (- n 1)))))
                (define o? (lambda (n) (if (= n 0) false (e? (- n 1)))))
                (let ((e? (lambda (n) "shadowed")))
                   (o? 5)))`, "true"},
		{"Meta-Circular Eval", `
            (begin
                (define my-plus (quote +))
                (define expr (list my-plus 1 (list my-plus 2 3)))
                (eval expr))`, "6"},
		{"Closure Persistence", `
            (begin
                (define make-stepper (lambda (n step) (lambda () (set! n (+ n step)) n)))
                (define s1 (make-stepper 0 5))
                (define s2 (make-stepper 10 2))
                (s1) (s1) ; 5, 10
                (s2) (s2) ; 12, 14
                (+ (s1) (s2)))`, "31"},
		{"Macro Hygiene Clarification", `
            (begin
                (defmacro swap-add (a b) (list (quote +) b a))
                (let ((my-plus (lambda (x y) (* x y))))
                    (swap-add 2 3)))`, "5"},
		{"Code Injection", `
            (let ((op-str "+")
                  (val 100))
                ((eval (string->symbol op-str)) val val))`, "200"},
		{"Grand Pipeline", `
            (reduce + 0 
                (map (lambda (x) (* x 2)) 
                    (filter (lambda (x) (> x 10)) 
                        (map (lambda (n) (pow n 2)) (list 1 2 3 4 5)))))`, "82"},
		{"Large Sum TCO", `
            (begin
                (define iter-sum (lambda (n acc)
                    (if (= n 0) acc (iter-sum (- n 1) (+ n acc)))))
                (iter-sum 1000 0))`, "500500"},

		{"Dynamic Function Apply", `
            (begin
                (define name "double")
                (eval (list (quote define) (string->symbol name) (lambda (x) (* 2 x))))
                (apply (eval (string->symbol name)) (list 50)))`, "100"},
		{"Lexical Scope Deep Test", `
            (let ((x 10))
                (let ((f (lambda () x)))
                    (let ((x 20))
                        (f))))`, "10"},
		{"Ping-Pong State", `
            (let ((count 0))
                (begin
                    (define ping (lambda (n) 
                        (if (= n 0) count (begin (set! count (+ count 1)) (pong (- n 1))))))
                    (define pong (lambda (n) 
                        (if (= n 0) count (begin (set! count (+ count 1)) (ping (- n 1))))))
                    (ping 10)))`, "10"},
		{"Macro Dispatcher", `
            (begin
                (define build-op (lambda (type)
                    (if (= type 1) (quote +) (quote *))))
                (defmacro run-op (type a b)
                    (list (build-op type) a b))
                (list (run-op 1 10 20) (run-op 2 10 20)))`, "(30 200)"},
		{"GC Stress Test", `
            (begin
                (define loop (lambda (n)
                    (if (= n 0) "done"
                        (begin
                            (list 1 2 3 4 5) ; Throwaway list
                            (loop (- n 1))))))
                (loop 1000))`, "\"done\""},

		{"Anonymous Recursion Map", `
            (map 
                (lambda (n) 
                    ((lambda (f) (f f n)) 
                     (lambda (f n) (if (= n 0) 1 (* n (f f (- n 1))))))) 
                (list 1 2 3 4))`, "(1 2 6 24)"},

		{"Shared State Closures", `
            (let ((counter 0))
                (let ((inc (lambda () (set! counter (+ counter 1)) counter))
                      (dec (lambda () (set! counter (- counter 1)) counter)))
                    (list (inc) (inc) (dec) (inc))))`, "(1 2 1 2)"},

		{"Macro Error Recovery", `
            (begin
                (defmacro risky (x) (list (quote /) 10 x))
                (try 
                    (risky 0) 
                    (catch (e) "recovered")))`, "\"recovered\""},

		{"Deep Recursive Macro", `
            (begin
                (defmacro build-nested-if (n)
                    (if (= n 0) 
                        (quote "end") 
                        (list (quote if) true (list (quote build-nested-if) (- n 1)) (quote "else"))))
                (build-nested-if 5))`, "\"end\""},

		{"Closure in Loop capture", `
            (begin
                (define funcs (list))
                (define i 0)
                (while (< i 3)
                    (begin
                        (let ((captured-i i))
                            (set! funcs (append funcs (list (lambda () captured-i)))))
                        (set! i (+ i 1))))
                ; cadr yerine direkt indisle veya manuel car/cdr zinciriyle erişim
                (list ((car funcs)) ((car (cdr funcs))) ((car (cdr (cdr funcs))))))`, "(0 1 2)"},

		{"Apply Sum Stress", `
            (begin
                (define sum (lambda (args) (reduce + 0 args)))
                (apply sum (list (list 1 2 3 4 5))))`, "15"},

		{"Large Data Map Stress", `
            (begin
                (define range (lambda (n acc) 
                    (if (= n 0) acc (range (- n 1) (cons n acc)))))
                (define big-list (range 5000 (list)))
                (length (map (lambda (x) (+ x 1)) big-list)))`, "5000"},

		{"Ackermann(3, 3)", `
            (begin
                (define ack (lambda (m n)
                    (cond 
                        ((= m 0) (+ n 1))
                        ((and (> m 0) (= n 0)) (ack (- m 1) 1))
                        (else (ack (- m 1) (ack m (- n 1)))))))
                (ack 3 3))`, "61"},

		{"Ackermann(3, 4)", `
            (begin
                (define ack (lambda (m n)
                    (cond 
                        ((= m 0) (+ n 1))
                        ((and (> m 0) (= n 0)) (ack (- m 1) 1))
                        (else (ack (- m 1) (ack m (- n 1)))))))
                (ack 3 4))`, "125"},
	}

	interp := interpreter.NewInterpreter()
	// Add pi/e for preciser tests if needed but basic checks fine

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			val, err := interp.Evaluate(tt.input)
			if err != nil {
				t.Fatalf("Evaluate error: %s", err)
			}

			// For floats, direct string comparison might be flaky, but for these specific integers/values
			// "1", "2" etc. it should be safe.
			if val.String() != tt.expected {
				// simple fuzzy check for very close floats if needed?
				// For now strict check as our inputs produce clean numbers
				t.Errorf("Expected %s, got %s", tt.expected, val.String())
			}
		})
	}
}

func TestIO(t *testing.T) {
	interp := interpreter.NewInterpreter()

	// Create temp file
	fname := "testfile.txt"
	content := "hello world"

	// Write test
	writeCode := fmt.Sprintf(`(write-file "%s" "%s")`, fname, content)
	_, err := interp.Evaluate(writeCode)
	if err != nil {
		t.Fatalf("Write error: %s", err)
	}

	// Read test
	readCode := fmt.Sprintf(`(read-file "%s")`, fname)
	val, err := interp.Evaluate(readCode)
	if err != nil {
		t.Fatalf("Read error: %s", err)
	}

	// String() wraps strings in quotes, so we expect "\"hello world\""
	expected := "\"hello world\""
	if val.String() != expected {
		t.Errorf("Read expected %s, got %s", expected, val.String())
	}

	// Verify file on disk
	data, err := os.ReadFile(fname)
	if err != nil {
		t.Errorf("Unable to read file from disk: %s", err)
	}
	if string(data) != content {
		t.Errorf("Disk content mismatch. Expected %s, got %s", content, string(data))
	}

	// Cleanup
	os.Remove(fname)
}
