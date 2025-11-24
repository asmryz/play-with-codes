#!/bin/bash
for (( i=1; i<=100; i++ )); do
	echo "Create vscode $i"
	go run spawner.go "user-$i" "abc.123"
	#docker rm -f  "user-$i"
	#echo "removed $i"
done
