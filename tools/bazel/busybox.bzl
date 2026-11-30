# Copyright (c) 2026 Datacosmos.
# SPDX-License-Identifier: MIT

"""Alpine's pinned static BusyBox at the existing http_file-compatible label."""

def _busybox_static_impl(rctx):
    # APK v2 is a tar archive split across concatenated gzip members.
    # Bazel's native extractor reads every member and preserves file modes.
    rctx.download_and_extract(
        url = rctx.attr.urls,
        output = "file",
        sha256 = rctx.attr.sha256,
        type = "tar.gz",
    )
    rctx.file(
        "file/BUILD.bazel",
        """filegroup(
    name = "file",
    srcs = ["bin/busybox.static"],
    visibility = ["//visibility:public"],
)
""",
        executable = False,
    )
    return rctx.repo_metadata(reproducible = True)

busybox_static = repository_rule(
    implementation = _busybox_static_impl,
    attrs = {
        "sha256": attr.string(mandatory = True),
        "urls": attr.string_list(mandatory = True),
    },
)
