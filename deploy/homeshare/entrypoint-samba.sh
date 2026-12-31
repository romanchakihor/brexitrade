#!/bin/sh
set -eu

SMB_USER="${SMB_USER:-home}"
SMB_PASS="${SMB_PASS:-home}"

mkdir -p /share /var/log/samba /var/lib/samba/private /var/cache/samba /run/samba /etc/samba
chmod 0777 /share

# 1. Create smb.conf FIRST (smbpasswd requires /etc/samba/smb.conf to exist on Alpine!)
#    Note: "map to guest = Never" and "guest ok = no" are REQUIRED for Windows 11 24H2,
#    which blocks unauthenticated guest SMB sessions by default without prompting for credentials.
cat > /etc/samba/smb.conf <<EOF
[global]
   workgroup = WORKGROUP
   server string = BREXITRADE HomeShare
   server role = standalone server
   security = user
   passdb backend = tdbsam
   map to guest = Never
   server min protocol = SMB2
   smb ports = 445
   disable netbios = yes
   load printers = no
   printing = bsd
   printcap name = /dev/null
   disable spoolss = yes
   unix charset = UTF-8
   dos charset = CP866

[HomeShare]
   comment = HomeShare Shared Folder
   path = /share
   browseable = yes
   writable = yes
   read only = no
   guest ok = no
   valid users = ${SMB_USER}
   force user = root
   force group = root
   create mask = 0666
   force create mode = 0666
   directory mask = 0777
   force directory mode = 0777
EOF

# 2. Validate smb.conf syntax
testparm -s /etc/samba/smb.conf >/dev/null

# 3. Ensure system user and Samba tdbsam credentials exist
if ! id "$SMB_USER" >/dev/null 2>&1; then
  adduser -D -H -s /sbin/nologin "$SMB_USER"
fi

printf '%s\n%s\n' "$SMB_PASS" "$SMB_PASS" | smbpasswd -c /etc/samba/smb.conf -a -s "$SMB_USER" >/dev/null
smbpasswd -c /etc/samba/smb.conf -e "$SMB_USER" >/dev/null

exec smbd --foreground --no-process-group --debug-stdout --configfile=/etc/samba/smb.conf
