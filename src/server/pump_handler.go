func (c *Client) readPump() {
	scanner := bufio.NewScanner(c.conn)
	for scanner.scan():
		txt := scanner.Text()
		cmd := protocol.Parse(txt)

