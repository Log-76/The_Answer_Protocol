package parsing

import ("os")

def parsing(file string)
{
	data, err = os.Open(file)
	if err != nil
		return nil, err
	defer data.Close()
}