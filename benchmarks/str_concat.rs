fn main() {
    let mut s = String::new();
    let mut i = 0;
    while i < 10_000 {
        s.push_str("a");
        i += 1;
    }
    println!("{}", s.len());
}
