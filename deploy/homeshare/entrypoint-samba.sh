#!/bin/sh
set -e

SMB_USER="${SMB_USER:-home}"
SMB_PASS="${SMB_PASS:-home}"

mkdir -p /share /var/log/samba /var/lib/samba/private /run/samba
chmod 0777 /share

if ! id "$SMB_USER" >/dev/null 2>&1; then
  adduser -D -H -s /sbin/nologin "$SMB_USER"
fi

printf '%s\n%s\n' "$SMB_PASS" "$SMB_PASS" | smbpasswd -a -s "$SMB_USER" >/dev/null

cat > /etc/samba/smb.conf <<EOF
[global]
   workgroup = WORKGROUP
   server string = HomeShare Server
   server role = standalone server
   security = user
   map to guest = Bad User
   guest account = nobody
   server min protocol = SMB2
   hosts allow = 127. 192.168. 10. 172.16. 172.17. 172.18. 172.19. 172.20. 172.21. 172.22. 172.23. 172.24. 172.25. 172.26. 172.27. 172.28. 172.29. 172.30. 172.31.
   hosts deny = ALL
   load printers = no
   printing = bsd
   printcap name = /dev/null
   disable spoolss = yes
   unix charset = UTF-8
   dos charset = CP866

[HomeShare]
   comment = Home Wi-Fi Shared Files
   path = /share
   browseable = yes
   writable = yes
   read only = no
   guest ok = yes
   force user = root
   create mask = 0666
   force create mode = 0666
   directory mask = 0777
   force directory mode = 0777
EOF

exec smbd --foreground --no-process-group --log-stdout
