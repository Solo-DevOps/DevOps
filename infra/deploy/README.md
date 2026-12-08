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

This is a manual deployment. Continuous deployment with GitHub Actions comes later and uses the secrets below.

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

## GitHub Secrets

Workflows that deploy to the VM get the connection details from GitHub Secrets
(*Settings → Secrets and variables → Actions*), never from the workflow files or the repository.
Secret values cannot be read back after they are saved; to change one, set it again.

| Secret | Contents |
|---|---|
| `SSH_HOST` | The VM's public IP address |
| `SSH_USER` | The admin user on the VM (`azureuser`) |
| `SSH_PRIVATE_KEY` | Private key of a dedicated deploy key pair (see below) |
| `SSH_KNOWN_HOSTS` | Output of `ssh-keyscan <SSH_HOST>`, so the workflow can verify it connects to the right server |

### The deploy key

GitHub Actions uses its own key pair, not a personal key. It has no passphrase, because a workflow cannot
type one, so it must only ever be stored in GitHub Secrets. If it leaks, remove its line from
`~/.ssh/authorized_keys` on the VM; personal keys are not affected.

```powershell
# Create the key pair (no passphrase)
ssh-keygen -t ed25519 -f "$HOME\.ssh\whoknows_deploy" -C "github-actions-deploy" -N '""'

# Allow it on the VM
Get-Content "$HOME\.ssh\whoknows_deploy.pub" | ssh azureuser@4.165.103.251 "cat >> ~/.ssh/authorized_keys"

# Test it
ssh -i "$HOME\.ssh\whoknows_deploy" azureuser@4.165.103.251 "echo deploy key works"

# The server's host keys for SSH_KNOWN_HOSTS
ssh-keyscan 4.165.103.251
```

The OpenSSH that ships with Windows may fail with `choose_kex: unsupported KEX method`. Then take the
host keys from your own `known_hosts`, which were saved when you first connected:

```powershell
Select-String "4.165.103.251" "$HOME\.ssh\known_hosts" | ForEach-Object { $_.Line }
```

To check that the secrets work, run the **Check server connection** workflow from the Actions tab.
It connects with the deploy key and prints whether the service is active.

The value of `SSH_PRIVATE_KEY` is the whole content of `whoknows_deploy` (the file without `.pub`),
including the `-----BEGIN` and `-----END` lines.
