package azure

import (
	"context"
	"fmt"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/storage/azblob"
)

type Client struct {
	client        *azblob.Client
	containerName string
}

func NewAzureClient(accountUrl string, containerName string) (*Client, error) {
	credential, err := azidentity.NewDefaultAzureCredential(nil)

	if err != nil {
		return nil, err
	}

	client, err := azblob.NewClient(accountUrl, credential, nil)
	if err != nil {
		return nil, err
	}

	return &Client{client, containerName}, nil
}

func (client *Client) UploadFile(context context.Context,
	localPath string, blobName string) error {
	file, err := os.OpenFile(localPath, os.O_RDONLY, 0)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}

	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			fmt.Println(err)
		}
	}(file)

	_, err = client.client.UploadFile(context, client.containerName, blobName,
		file, &azblob.UploadFileOptions{
			BlockSize:   int64(4 * 1024 * 1024),
			Concurrency: uint16(3),
		})

	if err != nil {
		return fmt.Errorf("failed to upload file: %w", err)
	}

	return nil
}
