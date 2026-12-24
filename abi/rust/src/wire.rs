// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Just enough of the protobuf wire format to copy fields without decoding
//! them, so that nothing a plugin does not know, such as a custom option, is
//! lost on the way to kiln.

/// One field of an encoded message.
pub(crate) struct Field<'a> {
    /// The field number.
    pub number: u32,
    /// The whole field: its tag and its value.
    pub raw: &'a [u8],
    /// The value of a length-delimited field, and empty for other types.
    pub payload: &'a [u8],
}

/// Returns the fields of an encoded message, in order.
pub(crate) fn fields(data: &[u8]) -> Result<Vec<Field<'_>>, String> {
    let mut out = Vec::new();
    let mut pos = 0;
    while pos < data.len() {
        let start = pos;
        let key = varint(data, &mut pos)?;
        let number = u32::try_from(key >> 3).map_err(|_| "a field number is too large")?;
        if number == 0 {
            return Err("a field has number 0".into());
        }
        let mut payload: &[u8] = &[];
        match key & 7 {
            0 => {
                varint(data, &mut pos)?;
            }
            1 => pos += 8,
            2 => {
                let len = usize::try_from(varint(data, &mut pos)?).map_err(|_| "a length is too large")?;
                let end = pos.checked_add(len).ok_or("a length is too large")?;
                payload = data.get(pos..end).ok_or("a field runs past the end")?;
                pos = end;
            }
            5 => pos += 4,
            // A group is kept whole, as an unknown field is.
            3 => pos = group_end(data, pos, number, 1)?,
            _ => return Err("an end of group has no start".into()),
        }
        if pos > data.len() {
            return Err("a field runs past the end".into());
        }
        out.push(Field { number, raw: &data[start..pos], payload });
    }
    Ok(out)
}

/// How deep groups go, as protobuf's decoders limit nesting.
const MAX_DEPTH: usize = 100;

/// Returns where the group of field `number` that starts before `pos`
/// ends: past its end tag. Groups inside it, `depth` deep, are skipped the
/// same way.
fn group_end(data: &[u8], mut pos: usize, number: u32, depth: usize) -> Result<usize, String> {
    if depth > MAX_DEPTH {
        return Err("groups are nested too deep".into());
    }
    loop {
        let key = varint(data, &mut pos)?;
        let inner = u32::try_from(key >> 3).map_err(|_| "a field number is too large")?;
        match key & 7 {
            0 => {
                varint(data, &mut pos)?;
            }
            1 => pos += 8,
            2 => {
                let len = usize::try_from(varint(data, &mut pos)?).map_err(|_| "a length is too large")?;
                pos = pos.checked_add(len).ok_or("a length is too large")?;
            }
            3 => pos = group_end(data, pos, inner, depth + 1)?,
            4 if inner == number => return Ok(pos),
            5 => pos += 4,
            _ => return Err("a group does not end".into()),
        }
        if pos > data.len() {
            return Err("a field runs past the end".into());
        }
    }
}

/// Reads a varint at `*pos` and moves past it.
fn varint(data: &[u8], pos: &mut usize) -> Result<u64, String> {
    let mut value = 0u64;
    for shift in (0..64).step_by(7) {
        let byte = *data.get(*pos).ok_or("a varint runs past the end")?;
        *pos += 1;
        value |= u64::from(byte & 0x7f) << shift;
        if byte < 0x80 {
            return Ok(value);
        }
    }
    Err("a varint is too long".into())
}

/// Returns the value of a field that is a varint, and None for other types.
pub(crate) fn varint_value(f: &Field<'_>) -> Option<u64> {
    let mut pos = 0;
    let key = varint(f.raw, &mut pos).ok()?;
    if key & 7 != 0 { None } else { varint(f.raw, &mut pos).ok() }
}

/// Appends a length-delimited field.
pub(crate) fn put_bytes(out: &mut Vec<u8>, number: u32, payload: &[u8]) {
    put_varint(out, (u64::from(number) << 3) | 2);
    put_varint(out, payload.len() as u64);
    out.extend_from_slice(payload);
}

/// Appends a varint.
fn put_varint(out: &mut Vec<u8>, mut v: u64) {
    while v >= 0x80 {
        out.push((v as u8) | 0x80);
        v >>= 7;
    }
    out.push(v as u8);
}

/// Returns the last value of the length-delimited field `number` of an
/// encoded message, as protobuf reads a singular field given twice.
pub(crate) fn last_bytes(data: &[u8], number: u32) -> Option<&[u8]> {
    fields(data).ok()?.into_iter().rev().find(|f| f.number == number).map(|f| f.payload)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn round_trip() {
        let mut data = Vec::new();
        put_bytes(&mut data, 1, b"a");
        data.extend_from_slice(&[0x10, 0x96, 0x01]); // field 2, varint 150
        put_bytes(&mut data, 536_870_911, &[0u8; 200]);
        put_bytes(&mut data, 1, b"b");
        let got = fields(&data).unwrap();
        let numbers: Vec<u32> = got.iter().map(|f| f.number).collect();
        assert_eq!(numbers, [1, 2, 536_870_911, 1]);
        assert_eq!(got[2].payload.len(), 200);
        assert_eq!(last_bytes(&data, 1), Some(&b"b"[..]));
        assert_eq!(got.iter().map(|f| f.raw.len()).sum::<usize>(), data.len());
        assert!(fields(&[0x0a, 0x05, 0x01]).is_err());
        assert!(fields(&[0x0b]).is_err());
    }

    #[test]
    fn groups() {
        // parameter "x", then group 20 holding group 21 and a varint.
        let data = [0x12, 0x01, b'x', 0xa3, 0x01, 0xab, 0x01, 0xac, 0x01, 0x08, 0x01, 0xa4, 0x01];
        let got = fields(&data).unwrap();
        assert_eq!(got.iter().map(|f| f.number).collect::<Vec<_>>(), [2, 20]);
        assert_eq!(got[1].raw, &data[3..]);
        assert!(fields(&[0xa3, 0x01, 0xac, 0x01]).is_err()); // ends another group
        assert!(fields(&[0xa4, 0x01]).is_err()); // an end with no start
        assert!(fields(&[0xa3, 0x01, 0x08]).is_err()); // never ends
        assert!(fields(&[0x00, 0x01]).is_err()); // field 0
        let deep: Vec<u8> = [0xab, 0x01].repeat(101).into_iter().chain([0xac, 0x01].repeat(101)).collect();
        assert!(fields(&deep).is_err());
        let ok: Vec<u8> = [0xab, 0x01].repeat(100).into_iter().chain([0xac, 0x01].repeat(100)).collect();
        assert_eq!(fields(&ok).unwrap().len(), 1);
    }
}
