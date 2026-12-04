package ports

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

var Top = []int{
	80, 443, 22, 21, 25, 3389, 110, 143, 53, 23, 445, 139, 135, 3306,
	8080, 8443, 8000, 8888, 587, 993, 995, 465, 5432, 1433, 1521, 27017, 6379, 5900,
	3000, 5000, 8081, 8008, 8181, 9090, 9000, 9200, 5601, 11211, 161, 162, 389, 636,
	88, 464, 5985, 5986, 5060, 5061, 1723, 1194, 500, 4500, 1701, 2049, 111, 2222,
	2082, 2083, 2086, 2087, 2095, 2096, 10000, 7001, 7002, 8009, 8834, 9443, 4443, 8880,
	8090, 8070, 8085, 8100, 7070, 7080, 9080, 9999, 3128, 1080, 8118, 9050, 8123, 6443,
	10250, 10255, 2375, 2376, 2379, 2380, 8472, 6783, 4789, 8500, 8200, 8600, 25565, 27015,
	28015, 9042, 7000, 7199, 9160, 5984, 6984, 9300, 5433, 26257, 50000, 1830, 1522, 3050,
	8086, 8087, 2003, 2004, 8125, 15672, 5672, 5671, 61616, 1883, 8883, 4369, 5222, 5269,
	5280, 6667, 6697, 194, 6660, 6669, 1099, 1098, 8686, 9100, 515, 631, 9101, 9102,
	9103, 179, 646, 520, 521, 1812, 1813, 69, 37, 123, 13, 7, 9, 17,
	19, 43, 70, 79, 101, 102, 113, 119, 109, 209, 210, 177, 427, 548,
	873, 990, 989, 992, 512, 513, 514, 540, 543, 544, 554, 1352, 1414, 1947,
	2000, 2001, 2121, 2601, 3260, 3269, 3268, 3690, 4040, 4190, 4444, 4445, 4567, 4848,
	4899, 5038, 5666, 5800, 5801, 5938, 6000, 6001, 6002, 6346, 6347, 6881, 7777, 8014,
	8020, 8028, 8042, 8069, 8333, 8530, 8531, 8554, 8649, 9001, 9002, 9091, 9418, 9535,
	9875, 9898, 9943, 10001, 10243, 11371, 16080, 16992, 16993, 18080, 18091, 18092, 19000, 20000,
	20547, 27018, 27019, 28017, 32768, 32769, 32770, 32771, 49152, 49153, 49154, 49155, 49156, 49157,
	50070, 50075, 50090, 55553, 60010, 60030, 8291, 8728, 8729, 44818, 47808, 20, 502, 1911,
	789, 2404, 4911, 9600, 1962, 5094, 2455, 22222, 62078, 32764, 37777, 34567, 1900, 5353,
	5355, 3702, 1645, 1646,
}

func Parse(spec string, topN int) ([]int, error) {
	if topN <= 0 || topN > len(Top) {
		topN = len(Top)
	}
	spec = strings.TrimSpace(spec)
	if spec == "" || spec == "top" {
		return append([]int(nil), Top[:topN]...), nil
	}
	if spec == "all" {
		return fullRange(1, 65535), nil
	}
	set := make(map[int]bool)
	for _, part := range strings.Split(spec, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, "-") {
			bounds := strings.SplitN(part, "-", 2)
			start, err1 := strconv.Atoi(strings.TrimSpace(bounds[0]))
			end, err2 := strconv.Atoi(strings.TrimSpace(bounds[1]))
			if err1 != nil || err2 != nil || start < 1 || end > 65535 || start > end {
				return nil, fmt.Errorf("invalid port range %q", part)
			}
			for port := start; port <= end; port++ {
				set[port] = true
			}
			continue
		}
		port, err := strconv.Atoi(part)
		if err != nil || port < 1 || port > 65535 {
			return nil, fmt.Errorf("invalid port %q", part)
		}
		set[port] = true
	}
	out := make([]int, 0, len(set))
	for port := range set {
		out = append(out, port)
	}
	sort.Ints(out)
	return out, nil
}

func fullRange(start, end int) []int {
	out := make([]int, 0, end-start+1)
	for port := start; port <= end; port++ {
		out = append(out, port)
	}
	return out
}
