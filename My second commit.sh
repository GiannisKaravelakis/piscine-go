#name=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .name')
#power=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .powerstats.power')
#gender=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .appearance.gender')

curl -s https://platform.zone01.gr/assets/superhero/all.json | jq -r '.[] | select(.id == 170) | "\(.name)\n\(.powerstats.power)\n\(.appearance.gender)"'
#name=${name//\"/}
#gender=${gender//\"/}

#printf "$name"
#printf "$power"
#printf "$gender"