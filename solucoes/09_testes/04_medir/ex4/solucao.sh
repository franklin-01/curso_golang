mkdir -p testdata/fuzz/FuzzInverter
printf 'go test fuzz v1\nstring("\\u00e9a")\n' > testdata/fuzz/FuzzInverter/acento
