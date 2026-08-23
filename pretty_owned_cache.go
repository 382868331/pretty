package pretty

type TYPEPrettyOwnedCache struct{ values map[string][]byte }
func NEWPrettyOwnedCache()*TYPEPrettyOwnedCache{return &TYPEPrettyOwnedCache{values:map[string][]byte{}}}
func (c *TYPEPrettyOwnedCache) Put(k string,v []byte){c.values[k]=append([]byte(nil),v...)}
func (c *TYPEPrettyOwnedCache) Get(k string)[]byte{
	v,ok:=c.values[k];if !ok{return nil}
	return append([]byte(nil),v...)
}
