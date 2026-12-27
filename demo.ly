// Call C's native abs() and puts() via FFI
extern fn abs(x);
extern fn puts(s);

// Recursive Lullaby function
fn fib(n) {
    if (n < 2) {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

puts("Lullaby + C FFI working!");
print abs(-42);
print fib(12);
