name=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .name')
power=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .powerstats.power')
gender=$(curl -s https://platform.zone01.gr/assets/superhero/all.json | jq '.[] | select ( .id == 170 ) | .appearance.gender')

name=${name//\"/}
gender=${gender//\"/}

echo "$name"
echo "$power"
echo "$gender"