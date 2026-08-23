package pretty

type TYPEPrettyOwnedCache struct{ values map[string][]byte }
func NEWPrettyOwnedCache()*TYPEPrettyOwnedCache{return &TYPEPrettyOwnedCache{values:map[string][]byte{}}}
func (c *TYPEPrettyOwnedCache) Put(k string,v []byte){c.values[k]=v}
func (c *TYPEPrettyOwnedCache) Get(k string)[]byte{return c.values[k]}
