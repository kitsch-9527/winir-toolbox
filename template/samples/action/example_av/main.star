# Thin entry: one directory that contains main.star becomes one .tbp.
# Keep this file to the fixed shape; put all logic in product.star.
load(":product.star", "product", "CFG")
load("@lib:run", "run")

run(CFG, product)
