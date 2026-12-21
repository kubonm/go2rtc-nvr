#!/bin/sh
set -e

OPT="/data/options.json"
STORAGE_PATH="/media/go2rtc-nvr"
SMB_MOUNTED=0

if [ -f "$OPT" ]; then
  CFG_PATH=$(jq -r '.storage_path // empty' "$OPT")
  if [ -n "$CFG_PATH" ]; then
    STORAGE_PATH="$CFG_PATH"
  fi
  SMB_URL=$(jq -r '.smb_url // empty' "$OPT")
  if [ -n "$SMB_URL" ]; then
    SMB_USER=$(jq -r '.smb_user // empty' "$OPT")
    SMB_PASS=$(jq -r '.smb_password // empty' "$OPT")
    MNT_DIR="/media/nvr_smb"
    mkdir -p "$MNT_DIR"
    OPTS="rw,vers=3.0,iocharset=utf8"
    if [ -n "$SMB_USER" ]; then
      OPTS="$OPTS,username=$SMB_USER,password=$SMB_PASS"
    else
      OPTS="$OPTS,guest"
    fi
    echo "Mounting SMB storage $SMB_URL -> $MNT_DIR"
    if mount -t cifs "$SMB_URL" "$MNT_DIR" -o "$OPTS"; then
      STORAGE_PATH="$MNT_DIR/go2rtc-nvr"
      SMB_MOUNTED=1
    else
      echo "WARNING: SMB mount failed, falling back to $STORAGE_PATH"
    fi
  fi
fi

mkdir -p "$STORAGE_PATH"
if [ "$SMB_MOUNTED" = "1" ]; then
  exec /usr/local/bin/go2rtc-nvr \
    -ha-options "$OPT" \
    -config /data/config.json \
    -data "$STORAGE_PATH" \
    -addr :8090
fi

exec /usr/local/bin/go2rtc-nvr \
  -ha-options "$OPT" \
  -config /data/config.json \
  -addr :8090
