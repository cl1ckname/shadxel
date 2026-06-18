const _out = new StaticArray<u32>(262144);

export function _getOutputPtr(): i32 { return changetype<i32>(_out); }

export function _drawRegion(
    x0: i32, y0: i32, z0: i32,
    x1: i32, y1: i32, z1: i32,
    t: i32,
): void {
    let i = 0;
    for (let y = y0; y <= y1; y++)
        for (let x = x0; x <= x1; x++)
            for (let z = z0; z <= z1; z++)
                _out[i++] = Draw(x, y, z, t);
}

@inline function color(r: i32, g: i32, b: i32): u32 {
    return (u32(r) << 24) | (u32(g) << 16) | (u32(b) << 8) | 1;
}

const NULL: u32 = 0;
