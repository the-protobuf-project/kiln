//! protoc-gen-echors is a kiln plugin for tests, the Rust twin of
//! protoc-gen-echo: it writes what it was given, each file to generate, its
//! edition, its messages and methods, and some of their facts, in the same
//! words.

use kiln_abi::factsv1::Name;
use kiln_abi::plugin::{self, Gen, GenResult};
use std::fmt::Write;

fn echo(g: &Gen) -> GenResult {
    let graph = g.ir()?;
    let facts = g.facts()?;
    let index = facts.index();
    let fact = |kind: &str, name: &str, file: &str, key: &str| -> String {
        let node = index.get(&Name::new(kind, name, file));
        node.and_then(|n| n.facts.get(key)).map(|f| f.value.get().to_owned()).unwrap_or_default()
    };
    let mut b = String::new();
    writeln!(b, "greeting {}", g.params().get("greeting").map_or("", String::as_str))?;
    for fd in g.files_to_generate() {
        let f = graph.file(fd.name()).ok_or("no graph of a file to generate")?;
        let file = &f.node.name;
        writeln!(b, "{file} {} syntax={} edition={}", g.edition(file).as_str_name(), f.syntax, f.edition)?;
        for m in &f.messages {
            let stored = fact("message", &m.node.name, file, "aip.stored");
            writeln!(b, "  message {} {:?} stored={stored}", m.node.name, m.node.comment)?;
        }
        for s in &f.services {
            for m in &s.methods {
                let class = fact("method", &m.node.name, file, "aip.method_class");
                let read_only = fact("method", &m.node.name, file, "aip.read_only");
                writeln!(b, "  method {} class={class} read_only={read_only}", m.node.name)?;
            }
        }
    }
    g.write("echo.txt", b);
    Ok(())
}

fn main() {
    plugin::run(echo);
}
