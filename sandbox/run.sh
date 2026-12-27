#!/usr/bin/env bash

set -euo pipefail
unset CDPATH
cd -- "$(dirname -- "$0")"

fail() {
    echo "sandbox: $1" >&2
    exit 1
}

if (( $# > 1 )) || [[ $# == 1 && $1 != --certs-only ]]; then
    fail "usage: bash run.sh [--certs-only]"
fi

# Accept a single literal host before interpolating into an OpenSSL extension.
extra_name() {
    local host=$1 part
    local -a parts
    [[ -n $host && $host != localhost && $host != 127.0.0.1 ]] || return 0
    IFS=. read -r -a parts <<< "$host"
    if [[ $host =~ ^[0-9.]+$ ]]; then
        [[ $host != *. && ${#parts[@]} == 4 ]] || return 1
        for part in "${parts[@]}"; do
            [[ $part =~ ^(0|[1-9][0-9]{0,2})$ && $part -le 255 ]] || return 1
        done
        echo ",IP:$host"
    else
        [[ ${#host} -le 253 && $host =~ ^[a-zA-Z0-9.-]+$ && $host != *. ]] || return 1
        for part in "${parts[@]}"; do
            [[ $part =~ ^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$ ]] || return 1
        done
        echo ",DNS:$host"
    fi
}

# Keep OpenSSL diagnostics and private input out of the launcher output.
ssl() {
    openssl "$@" 2>/dev/null
}

valid_pair() {
    local cert=$1.crt key=$1.key pub
    ssl x509 -in "$cert" | cmp -s - "$cert" &&
        ssl pkey -in "$key" -passin pass: | cmp -s - "$key" &&
        ssl pkey -in "$key" -passin pass: -check -noout >/dev/null &&
        pub=$(ssl pkey -in "$key" -passin pass: -pubout) &&
        [[ -n $pub && $pub == "$(ssl x509 -in "$cert" -pubkey -noout)" ]]
}

valid_server() {
    local cert=$1.crt names
    local -a verify=(verify -trusted ca.crt -x509_strict -purpose sslserver)
    valid_pair "$1" &&
        ssl "${verify[@]}" -verify_hostname localhost -verify_ip 127.0.0.1 "$cert" >/dev/null &&
        ssl "${verify[@]}" -verify_ip ::1 "$cert" >/dev/null &&
        ssl x509 -in "$cert" -checkend 604800 -noout >/dev/null &&
        ssl x509 -in "$cert" -noout -ext basicConstraints | grep -q 'CA:FALSE' &&
        names=$(ssl x509 -in "$cert" -noout -ext subjectAltName) &&
        [[ $names == *DNS:localhost,* ]] || return 1
    # Changing or removing the extra name must drop the old SAN.
    case $extra in
        ,IP:*) ssl "${verify[@]}" -verify_ip "${extra#,IP:}" "$cert" >/dev/null ;;
        ,DNS:*) [[ $names == *"DNS:${extra#,DNS:}" ]] ;;
        '') [[ ${names//[^,]/} == ,, ]] ;;
    esac
}

prepare_certificates() (
    export LC_ALL=C
    umask 077
    extra=$(extra_name "${YAMA_WEB_HOST:-}") || fail "invalid YAMA_WEB_HOST"
    [[ ! -L tls ]] || fail "unsafe tls directory"
    mkdir -p tls
    cd ./tls
    exec 9<.
    flock -n 9 || fail "cannot lock tls directory"
    chmod 700 .
    [[ $(stat -c %a .) == 700 ]] || fail "tls requires private filesystem permissions"
    for file in ca.crt ca.key server.crt server.key; do
        [[ ! -L $file && ( ! -e $file || -f $file ) ]] || fail "unsafe tls file"
        if [[ -e $file ]]; then
            [[ $(stat -c %h "$file") == 1 ]] || fail "unsafe linked tls file"
            chmod 600 "$file"
            [[ $(stat -c %a "$file") == 600 ]] || fail "cannot protect tls file"
        fi
    done

    # Only bootstrap trust in an empty directory, even if both CA files vanished.
    shopt -s nullglob dotglob
    existing=(*)
    tmp=$(mktemp -d .prepare.XXXXXXXX)
    trap 'rm -f "$tmp"/{ca,server}.{crt,key}; rmdir "$tmp"' EXIT
    args=(-x509 -newkey ec -pkeyopt ec_paramgen_curve:prime256v1 -noenc -config /dev/null)
    if (( ${#existing[@]} == 0 )); then
        ssl req "${args[@]}" -days 3650 -subj "/CN=YAMA sandbox CA" \
            -addext "basicConstraints=critical,CA:TRUE,pathlen:0" \
            -addext "subjectKeyIdentifier=hash" \
            -addext "keyUsage=critical,keyCertSign,cRLSign" \
            -keyout "$tmp/ca.key" -out "$tmp/ca.crt" || fail "cannot create sandbox CA"
        mv "$tmp"/ca.{key,crt} .
    fi
    valid_pair ca && ssl verify -trusted ca.crt -check_ss_sig -x509_strict ca.crt >/dev/null &&
        ssl x509 -in ca.crt -noout -ext basicConstraints | grep -q 'CA:TRUE' ||
        fail "incomplete or invalid sandbox CA"

    if ! valid_server server; then
        ssl req "${args[@]}" -days 365 -subj "/CN=YAMA sandbox dashboard" \
            -CA ca.crt -CAkey ca.key -passin pass: \
            -addext "basicConstraints=critical,CA:FALSE" \
            -addext "authorityKeyIdentifier=keyid:always" \
            -addext "keyUsage=critical,digitalSignature" \
            -addext "extendedKeyUsage=serverAuth" \
            -addext "subjectAltName=DNS:localhost,IP:127.0.0.1,IP:::1$extra" \
            -keyout "$tmp/server.key" -out "$tmp/server.crt" || fail "cannot issue server certificate"
        valid_server "$tmp/server" || fail "cannot verify server certificate"
        mv "$tmp"/server.{key,crt} .
    fi
)

prepare_certificates
if [[ ${1:-} == --certs-only ]]; then
    exit 0
fi

make -C .. build
chmod -R 700 configs
pkill yama && sleep 3
nohup ../bin/yama -config ./configs/config.yaml -metrics ./configs/metrics.yaml </dev/null >/dev/null 2>&1 &
nohup ../bin/yama-web -config ./configs/webui.yaml -graphs ./configs/graphs.yaml </dev/null >/dev/null 2>&1 &
