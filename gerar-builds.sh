#!/bin/bash
set -e

APP_NAME="raylib-go-catandmouseV2"
BUILD_DIR="./build"
GITHUB_PAGES_DIR="./docs"
RECURSOS_DIR="./recursos"

echo "Limpando builds anteriores..."
rm -rf "$BUILD_DIR"
mkdir -p "$BUILD_DIR"

#################################################################################
# 1. Compilar para Windows e compactar em ZIP
#################################################################################
echo "Compilando para Windows..."

rlpkg package --os windows --name "${APP_NAME}-windows" --out "${BUILD_DIR}/windows" .

# Verifica se o executável veio sem o sufixo "-windows" antes de renomear
if [ -f "${BUILD_DIR}/windows/${APP_NAME}.exe" ]; then
    mv "${BUILD_DIR}/windows/${APP_NAME}.exe" "${BUILD_DIR}/windows/${APP_NAME}-windows.exe"
fi

echo "- Copiando recursos..."
cp -rv "${RECURSOS_DIR}" "${BUILD_DIR}/windows/"

echo "- Compactando pasta..."
(cd "$BUILD_DIR/windows" && zip -r "../${APP_NAME}-windows.zip" ".")

echo "- Limpando pasta temporária.."
rm -rf "${BUILD_DIR}/windows"

#################################################################################
# 2. Compilar para WebAssembly (./build/wasm/index.html)
#################################################################################
echo "Compilando para WebAssembly..."

rlpkg package --os js --name "${APP_NAME}-wasm" --out "${BUILD_DIR}" .

echo "- Renomeando pasta para WebAssembly..."
mv "${BUILD_DIR}/${APP_NAME}" "${BUILD_DIR}/wasm"

echo "- Copiando recursos..."
cp -rv "${RECURSOS_DIR}" "${BUILD_DIR}/wasm/"

echo "- Compactando pasta..."
(cd "$BUILD_DIR/wasm" && zip -rv "../${APP_NAME}-wasm.zip" ".")

echo "- Movendo para pasta do Github Pages.."
rm -rf ${GITHUB_PAGES_DIR}/wasm
mv "${BUILD_DIR}"/wasm ${GITHUB_PAGES_DIR}/wasm





#################################################################################
# 3. Compilar para Linux e compactar
#################################################################################
echo "Compilando para Linux..."

rlpkg package --os linux --name "${APP_NAME}-linux" --data "${RECURSOS_DIR}" --out "${BUILD_DIR}/linux" .

echo "- Movendo arquivos para ${BUILD_DIR}..."
mv -v "${BUILD_DIR}/linux/"* "${BUILD_DIR}/"

echo "- Limpando pasta temporária..."
rm -rf "${BUILD_DIR}/linux"

# Se quiser compactar o binário do Linux em .tar.gz depois, use:
# (cd "$BUILD_DIR" && tar -czf "${APP_NAME}-linux.tar.gz" "${APP_NAME}-linux" && rm -rf "${APP_NAME}-linux")

echo "Build concluído com sucesso! Arquivos disponíveis em $BUILD_DIR:"
ls -lha "${BUILD_DIR}"

