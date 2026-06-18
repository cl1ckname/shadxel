function Draw(x: i32, y: i32, z: i32, t: i32): u32 {
    const d: f64 = x * x + y * y + z * z;
    const thr: f64 = 75.0 + Math.sin(2.0 * Math.PI / 10.0 * t) * 10.0;
    if (d < thr) {
        const sp: f64 = 100.0 * Math.sin(2.0 * Math.PI / 100.0 * t);
        return color(100 + i32(sp), 150 - i32(sp), 200);
    }
    return NULL;
}
