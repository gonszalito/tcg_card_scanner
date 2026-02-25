workspace(name = "tcg_lens_monorepo")

# Bazel workspace for the TCG Lens monorepo.
# This file is now wired for Go (rules_go + Gazelle) and Node/TS (rules_nodejs)
# as part of TECHNICAL_TASKS I-1 and ROADMAP M1.1.

load("@bazel_tools//tools/build_defs/repo:http.bzl", "http_archive")

# Go rules (rules_go) from bazel-contrib.
http_archive(
    name = "io_bazel_rules_go",
    urls = ["https://github.com/bazel-contrib/rules_go/archive/refs/heads/master.zip"],
    strip_prefix = "rules_go-master",
)

# Gazelle for Go/BUILD file generation.
http_archive(
    name = "bazel_gazelle",
    urls = ["https://github.com/bazelbuild/bazel-gazelle/archive/refs/heads/master.zip"],
    strip_prefix = "bazel-gazelle-master",
)

load(
    "@io_bazel_rules_go//go:deps.bzl",
    "go_register_toolchains",
    "go_rules_dependencies",
)
load("@bazel_gazelle//:deps.bzl", "gazelle_dependencies")

go_rules_dependencies()
go_register_toolchains()  # Uses a recent Go toolchain by default.
gazelle_dependencies()

# Node / TypeScript rules (legacy build_bazel_rules_nodejs, acceptable for bootstrap).
http_archive(
    name = "build_bazel_rules_nodejs",
    sha256 = "94070eff79305be05b7699207fbac5d2608054dd53e6109f7d00d923919ff45a",
    urls = [
        "https://github.com/bazelbuild/rules_nodejs/releases/download/5.8.2/rules_nodejs-5.8.2.tar.gz",
    ],
)

load(
    "@build_bazel_rules_nodejs//:repositories.bzl",
    "build_bazel_rules_nodejs_dependencies",
)

build_bazel_rules_nodejs_dependencies()

load("@build_bazel_rules_nodejs//:index.bzl", "npm_install")

# Single central npm workspace; individual apps will consume from this.
npm_install(
    name = "npm",
    package_json = "//:package.json",
    package_lock_json = "//:package-lock.json",
)

