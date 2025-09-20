#curl -s https://platform.zone01.gr/assets/superhero/all.json | 
#jq -r --arg hero_id "$HERO_ID" \ '.[] | select(.id == $hero_id) | ".connections.relatives"'

curl -s https://platform.zone01.gr/assets/superhero/all.json | 
jq -r --arg id "$HERO_ID" '.[] | select(.id|tostring == $id) | .connections.relatives' |
sed ':a;N;$!ba;s/\n/\\n/g'
