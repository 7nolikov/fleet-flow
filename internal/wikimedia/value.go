package wikimedia

import "encoding/json"

// jsonRawOrString keeps a statement value undecoded until its type is known.
type jsonRawOrString json.RawMessage

func (j *jsonRawOrString) UnmarshalJSON(b []byte) error {
	*j = append((*j)[:0], b...)
	return nil
}

func (j jsonRawOrString) toValue(typ string) (Value, bool) {
	switch typ {
	case "wikibase-entityid":
		var v struct {
			ID string `json:"id"`
		}
		if json.Unmarshal(j, &v) != nil || v.ID == "" {
			return Value{}, false
		}
		return Value{Item: v.ID}, true
	case "time":
		var v struct {
			Time string `json:"time"`
		}
		if json.Unmarshal(j, &v) != nil || v.Time == "" {
			return Value{}, false
		}
		return Value{Time: v.Time}, true
	default:
		return Value{}, true // other datatypes: counted, not decoded
	}
}
