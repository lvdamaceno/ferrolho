package importers

import "testing"

func TestBitwardenJSON(t *testing.T) {
	js := `{"encrypted":false,"folders":[{"id":"f1","name":"Banco"}],"items":[
	 {"folderId":"f1","type":1,"name":"Itaú","favorite":true,"notes":"n","login":{"username":"ana","password":"p@ss","totp":"GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ","uris":[{"uri":"https://itau.com.br"}]},"fields":[{"name":"pin","value":"1234","type":1}]},
	 {"type":2,"name":"Wi-Fi","notes":"senha-do-wifi"},
	 {"type":3,"name":"Visa","card":{"cardholderName":"ANA","number":"4111","expMonth":"12","expYear":"2030","code":"123"}}]}`
	items, err := Parse("auto", []byte(js))
	if err != nil || len(items) != 3 {
		t.Fatalf("%v %d", err, len(items))
	}
	a := items[0]
	if a.Folder != "Banco" || a.Value != "p@ss" || !a.Favorite || a.TOTP == "" || a.Kind != "login" {
		t.Fatalf("%+v", a)
	}
	var hasPin bool
	for _, f := range a.Fields {
		if f.Name == "pin" && f.Secret {
			hasPin = true
		}
	}
	if !hasPin {
		t.Fatal("campo oculto não preservado")
	}
	if items[1].Kind != "note" || items[1].Value != "senha-do-wifi" || items[2].Kind != "card" {
		t.Fatalf("%+v %+v", items[1], items[2])
	}
	if _, err := Parse("auto", []byte(`{"encrypted":true,"items":[]}`)); err == nil {
		t.Fatal("exportação criptografada deveria ser recusada")
	}
}

func TestCSVFormats(t *testing.T) {
	cases := map[string]string{
		"chrome":       "name,url,username,password,note\nGitHub,https://github.com,ana,s3cret,x\n",
		"lastpass":     "url,username,password,totp,extra,name,grouping,fav\nhttps://a.com,u,pw,,notes,Site A,Trabalho,1\n",
		"1password":    "Title,Website,Username,Password,Notes,Type\nBanco,https://b.com,u,pw,n,Login\n",
		"keepass":      "\"Group\",\"Title\",\"Username\",\"Password\",\"URL\",\"Notes\"\n\"Root\",\"Mail\",\"u\",\"pw\",\"https://m.com\",\"\"\n",
		"bitwardencsv": "folder,favorite,type,name,notes,fields,reprompt,login_uri,login_username,login_password,login_totp\nPessoal,1,login,Netflix,,,0,https://n.com,u,pw,\n",
	}
	for name, csv := range cases {
		items, err := Parse("auto", []byte(csv))
		if err != nil || len(items) != 1 || items[0].Value == "" || items[0].Name == "" {
			t.Errorf("%s: %v %+v", name, err, items)
		}
	}
	items, _ := Parse("csv", []byte(cases["lastpass"]))
	if items[0].Folder != "Trabalho" || !items[0].Favorite || items[0].Name != "Site A" {
		t.Errorf("lastpass: %+v", items[0])
	}
	if _, err := Parse("auto", []byte("foo,bar\n1,2\n")); err == nil {
		t.Error("CSV desconhecido deveria falhar")
	}
	note, _ := Parse("csv", []byte("Title,Password,Notes,Type\nCofre,,segredo do cofre,Secure Note\n"))
	if len(note) != 1 || note[0].Kind != "note" || note[0].Value != "segredo do cofre" {
		t.Errorf("nota: %+v", note)
	}
}
