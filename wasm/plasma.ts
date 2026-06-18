function Draw(x: i32, y: i32, z: i32, t: i32): u32 {
    const fx: f64 = f64(x) * 0.15;
    const fy: f64 = f64(y) * 0.15;
    const fz: f64 = f64(z) * 0.15;
    const ft: f64 = f64(t) * 0.06;

    const v: f64 =
        Math.sin(fx + ft) +
        Math.sin(fy + ft * 1.31) +
        Math.sin(fz + ft * 0.71) +
        Math.sin(Math.sqrt(fx * fx + fy * fy + fz * fz) + ft);

    if (v < 1.0) return NULL;

    const hue: f64 = v * 1.5 + ft;
    const r: i32 = i32(128 + 127 * Math.sin(hue));
    const g: i32 = i32(128 + 127 * Math.sin(hue + 2.094));
    const b: i32 = i32(128 + 127 * Math.sin(hue + 4.189));
    return color(r, g, b);
}
