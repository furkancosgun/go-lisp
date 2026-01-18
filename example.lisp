; Example Lisp library file
; This file can be loaded using (load "example.lisp")

(define factorial (lambda (n)
    (if (< n 2)
        1
        (* n (factorial (- n 1))))))

(define fibonacci (lambda (n)
    (if (< n 2)
        n
        (+ (fibonacci (- n 1)) (fibonacci (- n 2))))))

(define square (lambda (x) (* x x)))

(define sum-list (lambda (lst)
    (reduce + 0 lst)))

; Helper macros
(defmacro unless (condition body)
    (list (quote if) condition (quote false) body))

(defmacro when (condition body)
    (list (quote if) condition body (quote false)))

; Constants
(define pi-approx 3.14159)
(define e-approx 2.71828)
