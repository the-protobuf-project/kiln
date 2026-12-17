//! Uses the kiln-abi crate of tpp_kiln.abi from another Bazel module, as a
//! plugin built with Bazel would.

use kiln_abi::google::protobuf::compiler::CodeGeneratorResponse;
use kiln_abi::header::{self, Info};
use kiln_abi::plugin::Options;
use kiln_abi::prost::Message;
use kiln_abi::{naming, pluginv1};

// The contract's messages are there, with the field of the Context.
#[test]
fn contract() {
    let context = pluginv1::Context { kiln_version: "v1.0.0".into(), ..Default::default() };
    assert_eq!(pluginv1::Context::decode(context.encode_to_vec().as_slice()).unwrap(), context);
    assert_eq!(pluginv1::KILN_CONTEXT_FIELD, 536_870_911);
}

// A plugin answers an empty request with the file it writes.
#[test]
fn serve() {
    let mut out = Vec::new();
    Options::default()
        .serve(&[][..], &mut out, |g| {
            g.write("hello.txt", header::render("#", &Info::default()) + "\nhello\n");
            Ok(())
        })
        .unwrap();
    let response = CodeGeneratorResponse::decode(out.as_slice()).unwrap();
    assert_eq!(response.error, None);
    assert_eq!(response.file[0].name(), "hello.txt");
}

// The naming helpers work.
#[test]
fn naming() {
    assert_eq!(naming::go_name("book_shelf"), "BookShelf");
}
