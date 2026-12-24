#!/bin/sh
set -e

OPTIONS=/data/options.json
MOUNT=/media/nvr_smb

option() { jq -r --arg key "$1" '.[$key] // empty' "$OPTIONS"; }

mount_smb() {
  user=$(option smb_user)
  opts="rw,vers=3.0,iocharset=utf8"
  if [ -n "$user" ]; then
    # A file keeps the password out of the process list and may contain commas.
    credentials=/run/smb-credentials
    (umask 077 && printf 'username=%s\npassword=%s\n' "$user" "$(option smb_password)" > "$credentials")
    opts="$opts,credentials=$credentials"
  else
    opts="$opts,guest"
  fi
  mkdir -p "$MOUNT"
  mount -t cifs "$1" "$MOUNT" -o "$opts"
}

set -- -config /data/config.json -addr :8090
if [ -f "$OPTIONS" ]; then
  set -- "$@" -ha-options "$OPTIONS"
  share=$(option smb_url)
  if [ -n "$share" ]; then
    echo "Mounting $share"
    if mount_smb "$share"; then
      mkdir -p "$MOUNT/go2rtc-nvr"
      set -- "$@" -data "$MOUNT/go2rtc-nvr"
    else
      echo "WARNING: cannot mount $share, recording to the local folder"
    fi
  fi
fi

exec /usr/local/bin/go2rtc-nvr "$@"
