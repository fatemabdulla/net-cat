package models

import (
	"bufio"
	"net"
)

type Client struct {
	Conn   net.Conn   
	Name   string        
	Writer *bufio.Writer 
	Reader *bufio.Reader 
}

func NewClient(conn net.Conn, name string) *Client {
	return &Client{
		Conn:   conn,
		Name:   name,
		Writer: bufio.NewWriter(conn),
		Reader: bufio.NewReader(conn),
	}
}

func (c *Client) Send(message string) error {
	_, err := c.Writer.WriteString(message)
	if err != nil {
		return err
	}
	return c.Writer.Flush()
}

func (c *Client) Close() error {
	return c.Conn.Close()
}