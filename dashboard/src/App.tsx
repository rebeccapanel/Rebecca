import "react-datepicker/dist/react-datepicker.css";
import { useEffect } from "react";
import { useTranslation } from "react-i18next";
import { RouterProvider } from "react-router-dom";
import { Direction } from "radix-ui";
import { router } from "./pages/Router";
import { isChristmasSeason } from "./utils/seasonal";

function App() {
	const { i18n } = useTranslation();
	useEffect(() => {
		document.documentElement.classList.toggle(
			"rb-seasonal-christmas",
			isChristmasSeason(),
		);
	}, []);
	return (
		<Direction.DirectionProvider dir={i18n.dir(i18n.language)}>
			<RouterProvider router={router} useTransitions={false} />
		</Direction.DirectionProvider>
	);
}

export default App;
