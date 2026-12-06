# Path candidates for the synthetic ExampleAV product.
#
# Product-specific constants belong in action/ (or the product's lib module),
# never in the shared @std / @lib layers. Replace these with your own install
# locations; keep them synthetic in the template.
#
# This module is NOT loaded by the default product.star. It is a placeholder
# for products whose install path must be probed. Usage (after copying this
# file to samples/lib/<your_product>/):
#
#   load("//lib/<your_product>/candidates.star", "candidates")
#   load("@std:file", "file")
#
#   def _detect_install_path():
#       for p in candidates():
#           if file.info(path = p).unwrap()[0]["exists"]:
#               return p
#       return ""
#
# Then put the result into CFG["install_path"] (or use it for conditional
# collection inside product(ctx)). Never add real customer paths here.
CANDIDATES = [
    "C:\\Program Files\\ExampleAV\\EndpointAgent",
    "C:\\Program Files (x86)\\ExampleAV\\EndpointAgent",
    "C:\\ProgramData\\ExampleAV\\EndpointAgent",
]

def candidates():
    return list(CANDIDATES)
