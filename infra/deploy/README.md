# Deployment

The Go backend runs on the [Azure VM](../azure/README.md) as a systemd service and is reachable on
**http://4.165.103.251**.

| | |
|---|---|
| Binary | `/opt/whoknows/whoknows` (single file; templates and static files are embedded) |
| Configuration | `/etc/whoknows/whoknows.env` (`PORT=80`, `GIN_MODE=release`, `DATABASE_PATH`, generated `SECRET_KEY`) |
| Database | `/var/lib/whoknows/whoknows.db` |
| Service | `whoknows` (`/etc/systemd/system/whoknows.service`), runs as the system user `whoknows` |

The service restarts automatically if the process crashes (`Restart=always`) and starts on boot (`systemctl enable`).
It listens on port 80 without running as root, using the `CAP_NET_BIND_SERVICE` capability.

This is a manual deployment. Continuous deployment with GitHub Actions comes later.

## First time: set up the server

Copy the setup files to the VM and run the setup script (from the repository root):

```powershell
scp infra/deploy/setup_server.sh infra/deploy/whoknows.service azureuser@4.165.103.251:~
ssh azureuser@4.165.103.251 "sudo bash setup_server.sh"
```

The script creates the `whoknows` user, the folders, the configuration file with a random `SECRET_KEY`
and installs and enables the service. Running it again keeps the existing configuration.

## Deploy a new version

From the repository root:

```powershell
./infra/deploy/deploy.ps1
```

The script cross-compiles the server for Linux (`GOOS=linux GOARCH=amd64 CGO_ENABLED=0`), uploads it with `scp`
and restarts the service.

## Sample data

A fresh database has no pages. To add the sample pages (run on the VM):

```bash
sudo -u whoknows bash -c 'cd /var/lib/whoknows; set -a; . /etc/whoknows/whoknows.env; /opt/whoknows/whoknows-seed'
```

The `cd` matters: the seed program looks for an optional `.env` file in the current folder, and the
`whoknows` user is not allowed to read your home folder.

## Check that it works

```powershell
curl http://4.165.103.251/health        # {"status":"ok"}
```

On the VM:

```bash
systemctl status whoknows               # running?
journalctl -u whoknows -f               # follow the logs (Ctrl+C to stop)
sudo systemctl restart whoknows         # restart manually
```

Test the automatic restart by killing the process; systemd starts it again after 2 seconds:

```bash
sudo systemctl kill -s KILL whoknows && sleep 3 && systemctl is-active whoknows
```
