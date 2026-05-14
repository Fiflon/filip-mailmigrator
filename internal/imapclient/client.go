package imapclient

import (
	"filip-mail-migrator/internal/parser"
	"log"
	"strconv"

	"github.com/andelf/go-curl"
)

type CurlIMAPClient struct {
	url      string
	username string
	password string
	port     int
}

func NewCurlIMAPClient(server, login, password string, port int) *CurlIMAPClient {
	return &CurlIMAPClient{
		url:      server,
		username: login,
		password: password,
		port:     port,
	}
}

func (client *CurlIMAPClient) FetchUIDs(folderName string) ([]int, error) {
	easy := curl.EasyInit()
	defer easy.Cleanup()

	responseData := ""

	easy.Setopt(curl.OPT_URL, "imaps://"+client.url+"/"+folderName)
	easy.Setopt(curl.OPT_USERPWD, client.username+":"+client.password)
	easy.Setopt(curl.OPT_PORT, client.port)
	easy.Setopt(curl.OPT_CUSTOMREQUEST, "UID SEARCH ALL")
	easy.Setopt(curl.OPT_WRITEFUNCTION, func(buf []byte, userdata any) bool {
		responseData += string(buf)
		return true
	})
	if err := easy.Perform(); err != nil {
		return nil, err
	}

	log.Printf("RESPONSE: %v", responseData)

	return parser.ParseSearch(responseData)

}

func (client *CurlIMAPClient) FetchMessage(folderName string, uid uint32) (string, error) {
	easy := curl.EasyInit()
	defer easy.Cleanup()

	emailBody := ""

	easy.Setopt(curl.OPT_URL, "imaps://"+client.url+"/"+folderName+"/;UID="+strconv.Itoa(int(uid)))
	easy.Setopt(curl.OPT_USERPWD, client.username+":"+client.password)
	easy.Setopt(curl.OPT_PORT, client.port)
	easy.Setopt(curl.OPT_WRITEFUNCTION, func(buf []byte, userdata any) bool {
		emailBody += string(buf)
		return true
	})
	if err := easy.Perform(); err != nil {
		log.Printf("Nie udało się fetchowac maila z UID %v: %v", uid, err)
	}

	return emailBody, nil
}
