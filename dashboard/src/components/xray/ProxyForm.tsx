import type { ComponentPropsWithoutRef, ReactNode, RefObject } from "react";
import { useTranslation } from "react-i18next";
import { Network } from "lucide-react";
import { cn } from "lib/cn";
import { Field, FieldLabel, FieldError } from "../ui/field";
import { FieldHint } from "../ui/field-hint";
import { DialogTitle, DialogDescription } from "../ui/dialog";
import { TabsList, TabsTrigger } from "../ui/tabs";
import { InboundSectionNav } from "../InboundsManager/InboundSectionNav";

export const proxyDialogClass =
	"flex max-h-[min(860px,calc(100dvh-8rem))] flex-col gap-0 overflow-clip p-0 sm:max-w-4xl max-md:inset-x-3 max-md:top-3 max-md:bottom-3 max-md:max-h-none max-md:w-auto max-md:max-w-none max-md:translate-x-0 max-md:translate-y-0 inbound-form-modal";
export function ProxyFormHeader({
	activeTab,
	formBodyRef,
	title,
	protocol,
	targetsLabel,
}: {
	activeTab: number;
	formBodyRef: RefObject<HTMLDivElement | null>;
	title: string;
	protocol: string;
	targetsLabel: string;
}) {
	const { t } = useTranslation();
	return (
		<div className="flex flex-col gap-2 border-b bg-background px-4 pb-2 pt-3 pe-12 md:gap-3 md:px-5 md:pb-3 md:pt-4">
			<div className="flex min-w-0 items-center gap-3">
				<div className="flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/15 text-primary">
					<Network className="size-4" />
				</div>
				<div className="min-w-0">
					<DialogTitle className="truncate text-base font-semibold">
						{title}
					</DialogTitle>
					<DialogDescription className="truncate text-xs text-muted-foreground">
						{protocol}
					</DialogDescription>
				</div>
			</div>
			<TabsList className="grid w-full grid-cols-3">
				<TabsTrigger value="0">{t("form")}</TabsTrigger>
				<TabsTrigger value="1">{t("json")}</TabsTrigger>
				<TabsTrigger value="2">{targetsLabel}</TabsTrigger>
			</TabsList>
			{activeTab === 0 ? (
				<InboundSectionNav containerRef={formBodyRef} resetKey={activeTab} />
			) : null}
		</div>
	);
}
export const FormLabel = ({
	helpKey,
	className,
	children,
	...props
}: ComponentPropsWithoutRef<typeof FieldLabel> & { helpKey?: string }) => {
	const { t } = useTranslation();
	return (
		<FieldLabel
			{...props}
			className={cn("font-semibold after:content-none", className)}
		>
			<span className="inline-flex items-center gap-1.5">
				{children}
				{helpKey ? <FieldHint>{t(helpKey)}</FieldHint> : null}
			</span>
		</FieldLabel>
	);
};

export const FormControl = ({
	className,
	isInvalid,
	isRequired,
	required,
	...props
}: ComponentPropsWithoutRef<typeof Field> & {
	isInvalid?: boolean;
	isRequired?: boolean;
	required?: boolean;
}) => {
	const classes = (className ?? "").split(/\s+/);
	const isToggleRow =
		classes.includes("flex") && classes.includes("items-center");
	return (
		<Field
			{...props}
			onClick={(event) => {
				props.onClick?.(event);
				const target = event.target as HTMLElement;
				if (
					isToggleRow &&
					target.closest("label") &&
					!target.closest("button, input")
				)
					event.currentTarget
						.querySelector<HTMLElement>("[role='switch']")
						?.click();
			}}
			data-invalid={isInvalid || undefined}
			className={cn(
				isToggleRow &&
					"flex flex-row items-center justify-between gap-4 rounded-lg border bg-card/40 px-3 py-2.5",
				className,
			)}
		/>
	);
};

export function ProxyField({
	label,
	children,
	error,
	helpKey,
}: {
	label: ReactNode;
	children: ReactNode;
	error?: string;
	helpKey?: string;
}) {
	return (
		<FormControl isInvalid={!!error}>
			<FormLabel helpKey={helpKey}>{label}</FormLabel>
			{children}
			{error && <FieldError>{error}</FieldError>}
		</FormControl>
	);
}
export function ProxySection({
	id,
	title,
	children,
}: {
	id: string;
	title: string;
	children: ReactNode;
}) {
	return (
		<div
			className="flex flex-col gap-3 xray-dialog-section"
			data-form-section={id}
			data-form-section-title={title}
		>
			<p className="text-[0.875rem] font-semibold">{title}</p>
			{children}
		</div>
	);
}
