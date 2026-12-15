import type { ForwardedRef } from "react";
import { forwardRef } from "react";
import { faIR as fa } from "date-fns/locale/fa-IR";
import { ru } from "date-fns/locale/ru";
import { zhCN as zh } from "date-fns/locale/zh-CN";
import ReactDatePicker, { registerLocale } from "react-datepicker";

registerLocale("zh", zh);
registerLocale("zh-cn", zh);
registerLocale("ru", ru);
registerLocale("fa", fa);

const DatePicker = forwardRef(
	(props: any, ref: ForwardedRef<ReactDatePicker>) => (
		<ReactDatePicker {...props} ref={ref} />
	),
);

DatePicker.displayName = "DatePicker";

export default DatePicker;
