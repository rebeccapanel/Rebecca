import { buttonVariants } from "components/ui/button";
import { Reorder, useDragControls } from "framer-motion";
import { cn } from "lib/cn";
import { GripVertical } from "lucide-react";
import type { ReactNode } from "react";
import { useTranslation } from "react-i18next";

type ReorderItemProps<T> = {
	value: T;
	as?: "li" | "div";
	className?: string;
	disabled?: boolean;
	children: (handle: ReactNode) => ReactNode;
};

export const ReorderItem = <T,>({ value, as = "li", className, disabled, children }: ReorderItemProps<T>) => {
	const { t } = useTranslation();
	const controls = useDragControls();
	const handle = (
		<button
			type="button"
			title={t("a11y.dragToReorder")}
			aria-label={t("a11y.dragToReorder")}
			disabled={disabled}
			onPointerDown={(event) => controls.start(event)}
			className={cn(buttonVariants({ variant: "ghost", size: "icon-sm" }), "cursor-grab touch-none active:cursor-grabbing")}
		>
			<GripVertical className="size-4" />
		</button>
	);
	return (
		<Reorder.Item as={as} value={value} dragListener={false} dragControls={controls} className={className}>
			{children(handle)}
		</Reorder.Item>
	);
};
