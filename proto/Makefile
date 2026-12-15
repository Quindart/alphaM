.PHONY: gen lint breaking
gen: ; buf generate && ../scripts/fix-py-grpc-imports.sh
lint: ; buf lint
breaking: ; buf breaking --against '../.git#ref=refs/remotes/origin/main,subdir=proto'
