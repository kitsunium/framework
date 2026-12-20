# Keep module checks and test runs serial, including under make -j.
.NOTPARALLEL:
.PHONY: verify build test lint generate

verify build test lint generate:
	bash scripts/verify.sh $@
