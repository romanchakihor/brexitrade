#!/bin/sh
set -eu

SMB_USER="${SMB_USER:-home}"
SMB_PASS="${SMB_PASS:-home}"
SMB_QUOTA_GB="${SMB_QUOTA_GB:-1024}"

mkdir -p /share /var/log/samba /var/lib/samba/private /var/cache/samba /run/samba /etc/samba
chmod 0777 /share

DFREE_LINE=""
if [ -n "$SMB_QUOTA_GB" ] && [ "$SMB_QUOTA_GB" -gt 0 ] 2>/dev/null; then
  QUOTA_KB=$(( SMB_QUOTA_GB * 1024 * 1024 ))
  cat > /etc/samba/dfree.sh <<DFEOF
#!/bin/sh
QUOTA_KB=${QUOTA_KB}
USED_KB=\$(du -sk /share 2>/dev/null | awk '{print \$1}')
USED_KB=\${USED_KB:-0}
FREE_KB=\$(( QUOTA_KB - USED_KB ))
if [ "\$FREE_KB" -lt 0 ]; then
  FREE_KB=0
fi
FS_AVAIL_KB=\$(df -k /share 2>/dev/null | tail -1 | awk '{print \$4}')
if [ -n "\$FS_AVAIL_KB" ] && [ "\$FS_AVAIL_KB" -lt "\$FREE_KB" ] 2>/dev/null; then
  FREE_KB="\$FS_AVAIL_KB"
fi
printf '%s %s 1024\n' "\$QUOTA_KB" "\$FREE_KB"
DFEOF
  chmod 0755 /etc/samba/dfree.sh
  DFREE_LINE="   dfree command = /etc/samba/dfree.sh
   dfree cache time = 10"
fi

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
   comment = HomeShare Shared Folder (1 TB)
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
${DFREE_LINE}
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
