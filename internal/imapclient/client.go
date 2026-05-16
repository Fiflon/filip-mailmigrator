package imapclient

import (
	"filip-mail-migrator/internal/parser"
	"io"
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
	easy := client.newEasy("imaps://" + client.url + "/" + folderName)
	defer easy.Cleanup()

	responseData := ""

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
	easy := client.newEasy("imaps://" + client.url + "/" + folderName + "/;UID=" + strconv.Itoa(int(uid)))
	defer easy.Cleanup()

	emailBody := ""

	easy.Setopt(curl.OPT_WRITEFUNCTION, func(buf []byte, userdata any) bool {
		emailBody += string(buf)
		return true
	})
	if err := easy.Perform(); err != nil {
		log.Printf("Nie udało się fetchowac maila z UID %v: %v", uid, err)
	}

	return emailBody, nil
}

func (client *CurlIMAPClient) FetchMessageSize(folderName string, uid uint32) (int64, error) {
	easy := client.newEasy("imaps://" + client.url + "/" + folderName)
	defer easy.Cleanup()

	response := ""

	easy.Setopt(curl.OPT_CUSTOMREQUEST, "UID FETCH "+strconv.Itoa(int(uid))+" (RFC822.SIZE)")
	easy.Setopt(curl.OPT_WRITEFUNCTION, func(buf []byte, userdata any) bool {
		response += string(buf)
		return true
	})

	if err := easy.Perform(); err != nil {
		return 0, err
	}

	return parser.ParseFetchSize(response)
}

func (client *CurlIMAPClient) FetchMessageStream(folderName string, uid uint32, writer io.Writer) error {
	easy := client.newEasy("imaps://" + client.url + "/" + folderName + "/;UID=" + strconv.Itoa(int(uid)))
	defer easy.Cleanup()

	easy.Setopt(curl.OPT_WRITEFUNCTION, func(buf []byte, userdata any) bool {
		_, err := writer.Write(buf)
		return err == nil
	})
	if err := easy.Perform(); err != nil {
		log.Printf("Nie udało się fetchowac maila z UID %v: %v", uid, err)
	}

	return nil
}

func (client *CurlIMAPClient) AppendMessage(folderName string, reader io.Reader, size int64) error {
	easy := client.newEasy("imaps://" + client.url + "/" + folderName + "/")
	defer easy.Cleanup()

	easy.Setopt(curl.OPT_UPLOAD, 1)
	easy.Setopt(curl.OPT_INFILESIZE, int(size))

	easy.Setopt(curl.OPT_READFUNCTION, func(ptr []byte, userdata any) int {
		n, err := reader.Read(ptr)
		if err == io.EOF {
			return 0
		}
		if err != nil {
			return curl.READFUNC_ABORT
		}
		return n
	})

	return easy.Perform()
}

func (client *CurlIMAPClient) newEasy(url string) *curl.CURL {
	easy := curl.EasyInit()
	easy.Setopt(curl.OPT_URL, url)
	easy.Setopt(curl.OPT_USERPWD, client.username+":"+client.password)
	easy.Setopt(curl.OPT_PORT, client.port)
	return easy
}
