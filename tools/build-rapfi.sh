#!/bin/sh
set -eu
# Exact source and matching network gitlink. No native-only instructions.
revision=1387d11312190ec66665d361ff07a7c70221b78a
networks=7eeb19b55219a48138756293f92211a1539bab4d
source_dir=${1:?source directory}
output_dir=${2:?output directory}
git init "$source_dir"
git -C "$source_dir" remote add origin https://github.com/dhbloo/rapfi.git
git -C "$source_dir" fetch --depth 1 origin "$revision"
git -C "$source_dir" checkout --detach FETCH_HEAD
git -C "$source_dir" submodule update --init --depth 1 Networks
test "$(git -C "$source_dir/Networks" rev-parse HEAD)" = "$networks"
sse=OFF
neon=OFF
case "$(uname -m)" in
 x86_64) sse=ON ;;
 aarch64) neon=ON ;;
 *) echo "Unsupported Rapfi build architecture" >&2; exit 1 ;;
esac
cmake -S "$source_dir/Rapfi" -B "$source_dir/build" -DCMAKE_BUILD_TYPE=Release \
 -DNO_COMMAND_MODULES=ON -DUSE_SSE="$sse" -DUSE_AVX2=OFF -DUSE_AVX512=OFF \
 -DUSE_BMI2=OFF -DUSE_VNNI=OFF -DUSE_NEON="$neon" -DUSE_NEON_DOTPROD=OFF
cmake --build "$source_dir/build" --parallel 2
mkdir -p "$output_dir" "$output_dir/source"
cp "$source_dir/build/pbrain-rapfi" "$output_dir/"
cp "$source_dir/Networks/config-example/config.toml" "$output_dir/config.toml"
cp "$source_dir/Networks/classical/model210901.bin" "$output_dir/"
cp "$source_dir/Networks/mix9svq/"*.bin.lz4 "$output_dir/"
cp "$source_dir/Copying.txt" "$source_dir/AUTHORS" "$output_dir/source/"
cp "$source_dir/Networks/LICENSE" "$output_dir/source/NETWORKS-LICENSE"
# Corresponding source accompanies the binary, including vendored dependencies.
tar --exclude=.git --exclude=build -czf "$output_dir/source/rapfi-source.tar.gz" -C "$source_dir" .
printf '%s\n%s\n' "$revision" "$networks" > "$output_dir/source/revisions.txt"
