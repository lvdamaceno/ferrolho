#!/bin/sh
# Recalcula os hashes SRI dos scripts de docs/share.html (rode após editar docs/share*.js).
cd "$(dirname "$0")/../docs" || exit 1
for f in share-kdf.js share-crypto.js share.js; do
  h="sha384-$(openssl dgst -sha384 -binary "$f" | openssl base64 -A)"
  sed -i.bak -E "s|<script src=\"$f\"( integrity=\"[^\"]*\")?( crossorigin=\"[^\"]*\")?></script>|<script src=\"$f\" integrity=\"$h\" crossorigin=\"anonymous\"></script>|" share.html
done
rm -f share.html.bak; grep -o '<script src[^>]*>' share.html
