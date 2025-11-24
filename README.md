<!-- Delete all containers with  pwd-setup_pwdnet network -->
docker rm -f $(docker ps --filter network=pwd-setup_pwdnet -aq)

```sql
INSERT INTO users (username, password) VALUES ('asim', 'asim123');
INSERT INTO users (username, password) VALUES ('sara', 'sara123');
```

```sh
docker rm -f $(docker ps --filter network=pwd-setup_pwdnet -aq)
```

```sh
docker build -t code-server-image -f Dockerfile.code-server .
```

go run spawner.go saras
