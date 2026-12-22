// Copyright 2026 Srikanth K.
// SPDX-License-Identifier: Apache-2.0

//! Reading a JSON value as the text it was written in.

use serde::Deserialize;
use serde::de::{self, Deserializer, MapAccess, SeqAccess, Visitor};
use serde_json::value::RawValue;
use std::fmt;

/// The name serde_json gives the type of a raw value, which makes its
/// deserializer hand over the text as it was.
const TOKEN: &str = "$serde_json::private::RawValue";

/// Reads a raw value. From serde_json the text is exact. A declaration reads
/// its `Node` through `serde(flatten)`, which buffers what it reads and loses
/// the text: then the value is written again in compact form, with the keys in
/// the order they come and numbers as numbers.
pub(crate) fn deserialize<'de, D: Deserializer<'de>>(d: D) -> Result<Box<RawValue>, D::Error> {
    d.deserialize_newtype_struct(TOKEN, RawVisitor)
}

/// Reads a raw value that may be left out. A member that is there is a value.
pub(crate) fn deserialize_option<'de, D: Deserializer<'de>>(d: D) -> Result<Option<Box<RawValue>>, D::Error> {
    deserialize(d).map(Some)
}

/// Reads the JSON text of a raw value.
struct RawVisitor;

impl<'de> Visitor<'de> for RawVisitor {
    type Value = Box<RawValue>;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("any valid JSON value")
    }

    // serde_json: a map of one entry, the token and the text.
    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Self::Value, A::Error> {
        map.next_key::<String>()?.ok_or_else(|| de::Error::custom("no raw value"))?;
        RawValue::from_string(map.next_value::<String>()?).map_err(de::Error::custom)
    }

    // Buffered by serde(flatten).
    fn visit_newtype_struct<D: Deserializer<'de>>(self, d: D) -> Result<Self::Value, D::Error> {
        let text = Text::deserialize(d)?.0;
        RawValue::from_string(text).map_err(de::Error::custom)
    }
}

/// The compact JSON text of a value.
struct Text(String);

impl<'de> Deserialize<'de> for Text {
    fn deserialize<D: Deserializer<'de>>(d: D) -> Result<Self, D::Error> {
        d.deserialize_any(TextVisitor)
    }
}

struct TextVisitor;

impl<'de> Visitor<'de> for TextVisitor {
    type Value = Text;

    fn expecting(&self, f: &mut fmt::Formatter) -> fmt::Result {
        f.write_str("any valid JSON value")
    }

    fn visit_bool<E>(self, v: bool) -> Result<Text, E> {
        Ok(Text(v.to_string()))
    }

    fn visit_i64<E>(self, v: i64) -> Result<Text, E> {
        Ok(Text(v.to_string()))
    }

    fn visit_u64<E>(self, v: u64) -> Result<Text, E> {
        Ok(Text(v.to_string()))
    }

    fn visit_f64<E: de::Error>(self, v: f64) -> Result<Text, E> {
        let n = serde_json::Number::from_f64(v).ok_or_else(|| E::custom("not a JSON number"))?;
        Ok(Text(n.to_string()))
    }

    fn visit_str<E: de::Error>(self, v: &str) -> Result<Text, E> {
        serde_json::to_string(v).map(Text).map_err(E::custom)
    }

    fn visit_unit<E>(self) -> Result<Text, E> {
        Ok(Text("null".into()))
    }

    fn visit_none<E: de::Error>(self) -> Result<Text, E> {
        self.visit_unit()
    }

    fn visit_some<D: Deserializer<'de>>(self, d: D) -> Result<Text, D::Error> {
        Text::deserialize(d)
    }

    fn visit_seq<A: SeqAccess<'de>>(self, mut seq: A) -> Result<Text, A::Error> {
        let mut out = String::from("[");
        while let Some(Text(item)) = seq.next_element()? {
            if out.len() > 1 {
                out.push(',');
            }
            out.push_str(&item);
        }
        out.push(']');
        Ok(Text(out))
    }

    fn visit_map<A: MapAccess<'de>>(self, mut map: A) -> Result<Text, A::Error> {
        let mut out = String::from("{");
        while let Some((key, Text(value))) = map.next_entry::<String, Text>()? {
            if out.len() > 1 {
                out.push(',');
            }
            out.push_str(&serde_json::to_string(&key).map_err(de::Error::custom)?);
            out.push(':');
            out.push_str(&value);
        }
        out.push('}');
        Ok(Text(out))
    }
}
