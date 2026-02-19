#!/bin/bash

ID=$1
ROW=$2
COL=$3

print_board() {
    local board=$1
    echo "$board" | jq -r '.[] | 
        map(if . == 1 then "X" 
            elif . == -1 then "O" 
            else "." end) | 
        join(" ")'
}

GAME=$(curl -s http://localhost:8080/games/$ID)
BOARD=$(echo $GAME | jq '.board')

echo "Текущая доска:"
print_board "$BOARD"

NEW_BOARD=$(echo $BOARD | jq ".[$ROW][$COL] = 1")

RESPONSE=$(curl -s -X POST -H "Content-Type: application/json" \
     -d "{\"board\": $NEW_BOARD}" \
     http://localhost:8080/games/$ID)

echo -e "\nНовая доска:"
print_board "$(echo $RESPONSE | jq '.board')"