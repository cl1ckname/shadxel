function Draw(x: i32, y: i32, z: i32, t: i32): u32 {
    const dx: f64 = x - 25;
    const dy: f64 = y - 25;
    const dz: f64 = z - 25;
    const dist: f64 = Math.sqrt(dx * dx + dy * dy + dz * dz);
    const wave: f64 = Math.sin(dist - t * 4);
    if (wave > 0.2) {
        const r: i32 = 100 + i32(80.0 * Math.sin(t + x * 0.2));
        const g: i32 = 100 + i32(80.0 * Math.sin(t + y * 0.2));
        const b: i32 = 100 + i32(80.0 * Math.sin(t + z * 0.2));
        return color(r, g, b);
    }
    return NULL;
}
