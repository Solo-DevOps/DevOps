# Monitoring

## Postman monitor

A [Postman monitor](https://learning.postman.com/docs/monitoring-your-api/intro-monitors/) runs from Postman Cloud
every hour against the deployed server and emails us when a test fails.

The collection is kept in this repository: [`postman/whoknows_monitor.postman_collection.json`](postman/whoknows_monitor.postman_collection.json).

### What it checks

The collection has **one request**, `GET {{BASE_URL}}/api/search?q=devops&language=en`, because Postman's free plan
allows 1000 monitor requests a month, which is about one an hour. It calls the search API instead of `/health`, because
a search also needs the database: `/health` only shows that the process is running.

| Test | Fails when |
|---|---|
| Status code is 200 | The server is down, crashes or the search fails (500) |
| Response is JSON | Something else answers, e.g. an error page from a proxy |
| Body has a data array | The response format changed |
| Every result has the expected fields | A result is missing `title`, `url`, `language` or `content`, or has the wrong language |
| Response time is below the limit | The response takes 1000 ms or more (`MAX_RESPONSE_TIME_MS`) |

The limit is higher than the 200 ms in the course example, because the monitor runs from Postman Cloud, far from
the VM in Sweden Central.

The `Docker image` job in CI runs the same collection against the image with [newman](https://github.com/postmanlabs/newman),
so a change that would break the monitor fails the pull request before it is deployed.

### Set it up in Postman

1. In Postman, **Import** `postman/whoknows_monitor.postman_collection.json` into your personal workspace
   (not a team workspace: teams have stricter monitor limits).
2. Open the collection's **Variables** tab and check that `BASE_URL` is the deployed server (`http://4.165.103.251`).
3. Send the request once and check that all tests pass under **Test Results**.
4. Create the monitor from the collection: **Monitors → Create a Monitor**, run it on an **hour timer, every hour**,
   and turn on email notifications for failed runs (add the group's email addresses).
5. Click **Run** once to check that it runs from Postman Cloud.

Check the usage at <https://web.postman.co/usage/monitors>.

### Test the alert

Stop the service on the VM, run the monitor manually and check that the email arrives. Then start it again:

```bash
sudo systemctl stop whoknows    # on the VM
# Run the monitor in Postman and wait for the email
sudo systemctl start whoknows
```

### Run it locally

```bash
npx newman run monitoring/postman/whoknows_monitor.postman_collection.json --env-var BASE_URL=http://localhost:8080
```
