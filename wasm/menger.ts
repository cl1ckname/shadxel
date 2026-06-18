function isInMenger(x: i32, y: i32, z: i32): bool {
  while (x > 0 || y > 0 || z > 0) {
    if (
      (x % 3 == 1 && y % 3 == 1) ||
      (x % 3 == 1 && z % 3 == 1) ||
      (y % 3 == 1 && z % 3 == 1)
    )
      return false;
    x = x / 3;
    y = y / 3;
    z = z / 3;
  }
  return true;
}

function Draw(x: i32, y: i32, z: i32, t: i32): u32 {
  x = abs(x);
  y = abs(y);
  z = abs(z);
  if (isInMenger(x, y, z))
    return color(
      (80 + x + t * 0.1) % 255,
      (80 + y * 2) % 255,
      (80 + z * 9) % 255,
    );
  return NULL;
}
