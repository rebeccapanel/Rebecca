package backup

import "testing"

func TestStripMySQLDefiner(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"trigger", "/*!50003 CREATE*/ /*!50017 DEFINER=`root`@`localhost`*/ /*!50003 TRIGGER t BEFORE INSERT ON a FOR EACH ROW SET @x=1 */;;", "/*!50003 CREATE*/ /*!50017 */ /*!50003 TRIGGER t BEFORE INSERT ON a FOR EACH ROW SET @x=1 */;;"},
		{"view", "/*!50013 DEFINER=`old`@`%` SQL SECURITY DEFINER */", "/*!50013  SQL SECURITY DEFINER */"},
		{"procedure", "CREATE DEFINER=`root`@`127.0.0.1` PROCEDURE `p`()", "CREATE  PROCEDURE `p`()"},
		{"event", "/*!50106 CREATE*/ /*!50117 DEFINER='root'@'localhost'*/ /*!50106 EVENT `e`", "/*!50106 CREATE*/ /*!50117 */ /*!50106 EVENT `e`"},
		{"data row", "INSERT INTO `notes` VALUES (1,'DEFINER=`root`@`localhost`');", "INSERT INTO `notes` VALUES (1,'DEFINER=`root`@`localhost`');"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := stripMySQLDefiner(tc.in); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
