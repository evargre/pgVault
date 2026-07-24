import fs from "fs";

const filePath = new URL("../internal/view/static/js/locales/generated-locales.js", import.meta.url);

const newEntries = {
  Actions: {
    ca: "Accions", es: "Acciones", fr: "Actions", it: "Azioni", zh: "操作", ru: "Действия", pt: "Ações",
  },
  Active: {
    ca: "Actiu", es: "Activo", fr: "Actif", it: "Attivo", zh: "启用", ru: "Активно", pt: "Ativo",
  },
  "All backup tasks": {
    ca: "Totes les tasques de còpia", es: "Todas las tareas de copia", fr: "Toutes les tâches de sauvegarde",
    it: "Tutte le attività di backup", zh: "所有备份任务", ru: "Все задачи резервного копирования", pt: "Todas as tarefas de backup",
  },
  "All history": {
    ca: "Tot l'historial", es: "Todo el historial", fr: "Tout l'historique", it: "Tutta la cronologia", zh: "全部历史", ru: "Вся история", pt: "Todo o histórico",
  },
  "Apply filters": {
    ca: "Aplica filtres", es: "Aplicar filtros", fr: "Appliquer les filtres", it: "Applica filtri", zh: "应用筛选", ru: "Применить фильтры", pt: "Aplicar filtros",
  },
  "Avoid restore errors when an object is already absent.": {
    ca: "Evita errors de restauració quan un objecte ja no existeix.", es: "Evita errores de restauración cuando un objeto ya no existe.",
    fr: "Évite les erreurs de restauration lorsqu'un objet est déjà absent.", it: "Evita errori di ripristino quando un oggetto è già assente.",
    zh: "当对象已不存在时避免恢复错误。", ru: "Избегайте ошибок восстановления, если объект уже отсутствует.", pt: "Evita erros de restauração quando um objeto já está ausente.",
  },
  "Backup enabled": {
    ca: "Còpia activada", es: "Copia activada", fr: "Sauvegarde activée", it: "Backup abilitato", zh: "备份已启用", ru: "Резервное копирование включено", pt: "Backup ativado",
  },
  "Backup task (optional)": {
    ca: "Tasca de còpia (opcional)", es: "Tarea de copia (opcional)", fr: "Tâche de sauvegarde (facultatif)",
    it: "Attività di backup (facoltativo)", zh: "备份任务（可选）", ru: "Задача резервного копирования (необязательно)", pt: "Tarefa de backup (opcional)",
  },
  "Clean before restore": {
    ca: "Neteja abans de restaurar", es: "Limpiar antes de restaurar", fr: "Nettoyer avant restauration", it: "Pulizia prima del ripristino", zh: "恢复前清理", ru: "Очистка перед восстановлением", pt: "Limpar antes de restaurar",
  },
  "Clear filters": {
    ca: "Esborra filtres", es: "Borrar filtros", fr: "Effacer les filtres", it: "Cancella filtri", zh: "清除筛选", ru: "Сбросить фильтры", pt: "Limpar filtros",
  },
  "Copy to clipboard": {
    ca: "Copia al porta-retalls", es: "Copiar al portapapeles", fr: "Copier dans le presse-papiers", it: "Copia negli appunti", zh: "复制到剪贴板", ru: "Копировать в буфер обмена", pt: "Copiar para a área de transferência",
  },
  "Create database": {
    ca: "Crea la base de dades", es: "Crear base de datos", fr: "Créer la base de données", it: "Crea database", zh: "创建数据库", ru: "Создать базу данных", pt: "Criar base de dados",
  },
  "Create the database itself when the dump is restored.": {
    ca: "Crea la base de dades quan es restauri el dump.", es: "Crea la base de datos al restaurar el volcado.",
    fr: "Crée la base de données lors de la restauration du dump.", it: "Crea il database quando il dump viene ripristinato.",
    zh: "恢复转储时创建数据库本身。", ru: "Создаёт базу данных при восстановлении дампа.", pt: "Cria a base de dados quando o dump é restaurado.",
  },
  "Data only": {
    ca: "Només dades", es: "Solo datos", fr: "Données uniquement", it: "Solo dati", zh: "仅数据", ru: "Только данные", pt: "Apenas dados",
  },
  "Do not include PostgreSQL object comments.": {
    ca: "No incloure comentaris d'objectes PostgreSQL.", es: "No incluir comentarios de objetos PostgreSQL.",
    fr: "N'inclut pas les commentaires d'objets PostgreSQL.", it: "Non include i commenti degli oggetti PostgreSQL.",
    zh: "不包含 PostgreSQL 对象注释。", ru: "Не включать комментарии объектов PostgreSQL.", pt: "Não incluir comentários de objetos PostgreSQL.",
  },
  "Dump only the data": {
    ca: "Volcar només les dades", es: "Volcar solo los datos", fr: "Dumper uniquement les données", it: "Dump solo dei dati", zh: "仅转储数据", ru: "Дамп только данных", pt: "Exportar apenas os dados",
  },
  "Dump only the database structure": {
    ca: "Volcar només l'estructura", es: "Volcar solo la estructura", fr: "Dumper uniquement la structure", it: "Dump solo della struttura", zh: "仅转储数据库结构", ru: "Дамп только структуры", pt: "Exportar apenas a estrutura",
  },
  Email: {
    ca: "Correu electrònic", es: "Correo electrónico", fr: "E-mail", it: "Email", zh: "电子邮件", ru: "Электронная почта", pt: "E-mail",
  },
  "Exclude all table data from the backup.": {
    ca: "Exclou totes les dades de taules de la còpia.", es: "Excluir todos los datos de tablas de la copia.",
    fr: "Exclut toutes les données des tables de la sauvegarde.", it: "Esclude tutti i dati delle tabelle dal backup.",
    zh: "从备份中排除所有表数据。", ru: "Исключает все данные таблиц из резервной копии.", pt: "Exclui todos os dados das tabelas do backup.",
  },
  "Exclude comments": {
    ca: "Exclou comentaris", es: "Excluir comentarios", fr: "Exclure les commentaires", it: "Escludi commenti", zh: "排除注释", ru: "Исключить комментарии", pt: "Excluir comentários",
  },
  "Exclude comments from the dump": {
    ca: "Exclou comentaris del dump", es: "Excluir comentarios del volcado", fr: "Exclure les commentaires du dump", it: "Escludi commenti dal dump", zh: "从转储中排除注释", ru: "Исключить комментарии из дампа", pt: "Excluir comentários do dump",
  },
  "Exclude table definitions and other schema objects.": {
    ca: "Exclou definicions de taules i altres objectes d'esquema.", es: "Excluir definiciones de tablas y otros objetos del esquema.",
    fr: "Exclut les définitions de tables et autres objets de schéma.", it: "Esclude definizioni di tabelle e altri oggetti dello schema.",
    zh: "排除表定义和其他架构对象。", ru: "Исключает определения таблиц и другие объекты схемы.", pt: "Exclui definições de tabelas e outros objetos de esquema.",
  },
  "Executed at": {
    ca: "Executat a", es: "Ejecutado el", fr: "Exécuté le", it: "Eseguito il", zh: "执行时间", ru: "Выполнено", pt: "Executado em",
  },
  "Existing database": {
    ca: "Base de dades existent", es: "Base de datos existente", fr: "Base de données existante", it: "Database esistente", zh: "现有数据库", ru: "Существующая база данных", pt: "Base de dados existente",
  },
  "Expected backup missing": {
    ca: "Falta la còpia esperada", es: "Falta la copia esperada", fr: "Sauvegarde attendue manquante", it: "Backup previsto mancante", zh: "缺少预期备份", ru: "Ожидаемая резервная копия отсутствует", pt: "Backup esperado em falta",
  },
  GET: { ca: "GET", es: "GET", fr: "GET", it: "GET", zh: "GET", ru: "GET", pt: "GET" },
  Group: {
    ca: "Grup", es: "Grupo", fr: "Groupe", it: "Gruppo", zh: "分组", ru: "Группа", pt: "Grupo",
  },
  "Group / tag": {
    ca: "Grup / etiqueta", es: "Grupo / etiqueta", fr: "Groupe / étiquette", it: "Gruppo / tag", zh: "分组 / 标签", ru: "Группа / тег", pt: "Grupo / etiqueta",
  },
  "Guided restore": {
    ca: "Restauració guiada", es: "Restauración guiada", fr: "Restauration guidée", it: "Ripristino guidato", zh: "引导式恢复", ru: "Пошаговое восстановление", pt: "Restauração guiada",
  },
  ID: { ca: "ID", es: "ID", fr: "ID", it: "ID", zh: "ID", ru: "ID", pt: "ID" },
  Inactive: {
    ca: "Inactiu", es: "Inactivo", fr: "Inactif", it: "Inattivo", zh: "未启用", ru: "Неактивно", pt: "Inativo",
  },
  "Include commands that clean objects before recreating them.": {
    ca: "Inclou ordres que netegen objectes abans de recrear-los.", es: "Incluir comandos que limpian objetos antes de recrearlos.",
    fr: "Inclut des commandes qui nettoient les objets avant de les recréer.", it: "Include comandi che puliscono gli oggetti prima di ricrearli.",
    zh: "在重新创建对象之前包含清理命令。", ru: "Включает команды очистки объектов перед их пересозданием.", pt: "Inclui comandos que limpam objetos antes de recriá-los.",
  },
  "Include database creation command": {
    ca: "Inclou l'ordre de creació de la base de dades", es: "Incluir comando de creación de base de datos", fr: "Inclure la commande de création de base",
    it: "Includi comando di creazione database", zh: "包含创建数据库命令", ru: "Включить команду создания базы данных", pt: "Incluir comando de criação da base de dados",
  },
  "Local server storage": {
    ca: "Emmagatzematge local al servidor", es: "Almacenamiento local en el servidor", fr: "Stockage local sur le serveur",
    it: "Archiviazione locale sul server", zh: "本地服务器存储", ru: "Локальное хранилище на сервере", pt: "Armazenamento local no servidor",
  },
  "More details": {
    ca: "Més detalls", es: "Más detalles", fr: "Plus de détails", it: "Altri dettagli", zh: "更多详情", ru: "Подробнее", pt: "Mais detalhes",
  },
  "No encryption": {
    ca: "Sense xifratge", es: "Sin cifrado", fr: "Sans chiffrement", it: "Nessuna crittografia", zh: "无加密", ru: "Без шифрования", pt: "Sem encriptação",
  },
  "No successful executions found for the current selection.": {
    ca: "No s'han trobat execucions correctes per a la selecció actual.", es: "No se encontraron ejecuciones correctas para la selección actual.",
    fr: "Aucune exécution réussie trouvée pour la sélection actuelle.", it: "Nessuna esecuzione riuscita trovata per la selezione attuale.",
    zh: "当前选择未找到成功的执行记录。", ru: "Для текущего выбора не найдено успешных выполнений.", pt: "Nenhuma execução bem-sucedida encontrada para a seleção atual.",
  },
  "Notification enabled": {
    ca: "Notificació activada", es: "Notificación activada", fr: "Notification activée", it: "Notifica abilitata", zh: "通知已启用", ru: "Уведомление включено", pt: "Notificação ativada",
  },
  "Optional label to group backup tasks in filters and reports.": {
    ca: "Etiqueta opcional per agrupar tasques de còpia en filtres i informes.", es: "Etiqueta opcional para agrupar tareas de copia en filtros e informes.",
    fr: "Étiquette facultative pour regrouper les tâches de sauvegarde dans les filtres et rapports.", it: "Etichetta facoltativa per raggruppare le attività di backup in filtri e report.",
    zh: "可选标签，用于在筛选和报告中分组备份任务。", ru: "Необязательная метка для группировки задач резервного копирования в фильтрах и отчётах.", pt: "Etiqueta opcional para agrupar tarefas de backup em filtros e relatórios.",
  },
  "Other database": {
    ca: "Una altra base de dades", es: "Otra base de datos", fr: "Autre base de données", it: "Altro database", zh: "其他数据库", ru: "Другая база данных", pt: "Outra base de dados",
  },
  POST: { ca: "POST", es: "POST", fr: "POST", it: "POST", zh: "POST", ru: "POST", pt: "POST" },
  Password: {
    ca: "Contrasenya", es: "Contraseña", fr: "Mot de passe", it: "Password", zh: "密码", ru: "Пароль", pt: "Palavra-passe",
  },
  "PgVault will run this task according to its schedule.": {
    ca: "PgVault executarà aquesta tasca segons la seva programació.", es: "PgVault ejecutará esta tarea según su programación.",
    fr: "PgVault exécutera cette tâche selon sa planification.", it: "PgVault eseguirà questa attività secondo la sua pianificazione.",
    zh: "PgVault 将根据计划运行此任务。", ru: "PgVault будет выполнять эту задачу по расписанию.", pt: "O PgVault executará esta tarefa de acordo com o agendamento.",
  },
  "Pick a database, optionally narrow by backup task, then restore a successful execution to an existing database or another target.": {
    ca: "Trieu una base de dades, opcionalment filtreu per tasca de còpia i restaureu una execució correcta a una base existent o a un altre destí.",
    es: "Elige una base de datos, opcionalmente filtra por tarea de copia y restaura una ejecución correcta en una base existente u otro destino.",
    fr: "Choisissez une base de données, affinez éventuellement par tâche de sauvegarde, puis restaurez une exécution réussie vers une base existante ou une autre cible.",
    it: "Scegli un database, filtra facoltativamente per attività di backup, quindi ripristina un'esecuzione riuscita su un database esistente o un'altra destinazione.",
    zh: "选择数据库，可选按备份任务筛选，然后将成功的执行恢复到现有数据库或其他目标。", ru: "Выберите базу данных, при необходимости уточните задачу резервного копирования и восстановите успешное выполнение в существующую базу или другую цель.",
    pt: "Escolha uma base de dados, opcionalmente filtre por tarefa de backup e restaure uma execução bem-sucedida numa base existente ou noutro destino.",
  },
  "Remove existing objects before restore": {
    ca: "Elimina objectes existents abans de restaurar", es: "Eliminar objetos existentes antes de restaurar", fr: "Supprimer les objets existants avant restauration",
    it: "Rimuovi oggetti esistenti prima del ripristino", zh: "恢复前删除现有对象", ru: "Удалять существующие объекты перед восстановлением", pt: "Remover objetos existentes antes de restaurar",
  },
  Restore: {
    ca: "Restaura", es: "Restaurar", fr: "Restaurer", it: "Ripristina", zh: "恢复", ru: "Восстановить", pt: "Restaurar",
  },
  "S3 compatible storage": {
    ca: "Emmagatzematge compatible amb S3", es: "Almacenamiento compatible con S3", fr: "Stockage compatible S3", it: "Archiviazione compatibile S3", zh: "S3 兼容存储", ru: "Хранилище, совместимое с S3", pt: "Armazenamento compatível com S3",
  },
  "Select a database to see restorable executions.": {
    ca: "Seleccioneu una base de dades per veure execucions restaurables.", es: "Selecciona una base de datos para ver ejecuciones restaurables.",
    fr: "Sélectionnez une base de données pour voir les exécutions restaurables.", it: "Seleziona un database per vedere le esecuzioni ripristinabili.",
    zh: "选择数据库以查看可恢复的执行记录。", ru: "Выберите базу данных, чтобы увидеть доступные для восстановления выполнения.", pt: "Selecione uma base de dados para ver execuções restauráveis.",
  },
  "Start sending this notification as soon as it is saved.": {
    ca: "Comença a enviar aquesta notificació tan aviat com es desi.", es: "Empieza a enviar esta notificación en cuanto se guarde.",
    fr: "Commencez à envoyer cette notification dès qu'elle est enregistrée.", it: "Inizia a inviare questa notifica non appena viene salvata.",
    zh: "保存后立即开始发送此通知。", ru: "Начните отправлять это уведомление сразу после сохранения.", pt: "Comece a enviar esta notificação assim que for guardada.",
  },
  "Structure only": {
    ca: "Només estructura", es: "Solo estructura", fr: "Structure uniquement", it: "Solo struttura", zh: "仅结构", ru: "Только структура", pt: "Apenas estrutura",
  },
  "The cron expression to schedule the backup.": {
    ca: "L'expressió cron per programar la còpia.", es: "La expresión cron para programar la copia.", fr: "L'expression cron pour planifier la sauvegarde.",
    it: "L'espressione cron per pianificare il backup.", zh: "用于安排备份的 cron 表达式。", ru: "Cron-выражение для планирования резервного копирования.", pt: "A expressão cron para agendar o backup.",
  },
  Today: {
    ca: "Avui", es: "Hoy", fr: "Aujourd'hui", it: "Oggi", zh: "今天", ru: "Сегодня", pt: "Hoje",
  },
  "Triggered once per day for each monitored database that still has no successful backup today. Pick the databases to watch.": {
    ca: "S'activa un cop al dia per a cada base de dades monitoritzada que encara no tingui una còpia correcta avui. Trieu les bases a vigilar.",
    es: "Se activa una vez al día por cada base de datos monitorizada que aún no tenga una copia correcta hoy. Elige las bases a vigilar.",
    fr: "Déclenché une fois par jour pour chaque base surveillée qui n'a pas encore de sauvegarde réussie aujourd'hui. Choisissez les bases à surveiller.",
    it: "Attivato una volta al giorno per ogni database monitorato che non ha ancora un backup riuscito oggi. Scegli i database da monitorare.",
    zh: "对于今天仍无成功备份的每个受监控数据库，每天触发一次。选择要监控的数据库。", ru: "Срабатывает один раз в день для каждой отслеживаемой базы данных, у которой сегодня ещё нет успешной резервной копии. Выберите базы для мониторинга.",
    pt: "Disparado uma vez por dia para cada base de dados monitorizada que ainda não tenha um backup bem-sucedido hoje. Escolha as bases a vigiar.",
  },
  URL: { ca: "URL", es: "URL", fr: "URL", it: "URL", zh: "URL", ru: "URL", pt: "URL" },
  "Use IF EXISTS": {
    ca: "Utilitza IF EXISTS", es: "Usar IF EXISTS", fr: "Utiliser IF EXISTS", it: "Usa IF EXISTS", zh: "使用 IF EXISTS", ru: "Использовать IF EXISTS", pt: "Usar IF EXISTS",
  },
  "Use IF EXISTS when removing objects": {
    ca: "Utilitza IF EXISTS en eliminar objectes", es: "Usar IF EXISTS al eliminar objetos", fr: "Utiliser IF EXISTS lors de la suppression d'objets",
    it: "Usa IF EXISTS durante la rimozione degli oggetti", zh: "删除对象时使用 IF EXISTS", ru: "Использовать IF EXISTS при удалении объектов", pt: "Usar IF EXISTS ao remover objetos",
  },
  User: {
    ca: "Usuari", es: "Usuario", fr: "Utilisateur", it: "Utente", zh: "用户", ru: "Пользователь", pt: "Utilizador",
  },
  corrupted: {
    ca: "corrupte", es: "corrupto", fr: "corrompu", it: "corrotto", zh: "已损坏", ru: "повреждён", pt: "corrompido",
  },
  created: {
    ca: "creat", es: "creado", fr: "créé", it: "creato", zh: "已创建", ru: "создан", pt: "criado",
  },
  verified: {
    ca: "verificat", es: "verificado", fr: "vérifié", it: "verificato", zh: "已验证", ru: "проверен", pt: "verificado",
  },
};

const content = fs.readFileSync(filePath, "utf8");
const localesMatch = content.match(/export const generatedLocales = (\{[\s\S]*?\n\});\nexport const localeKeys/);
const localeKeysMatch = content.match(/export const localeKeys = \[([\s\S]*?)\];/);

const generatedLocales = eval("(" + localesMatch[1] + ")");
const localeKeys = JSON.parse("[" + localeKeysMatch[1].split("\n").filter((l) => l.trim().startsWith('"')).map((l) => l.trim().replace(/,$/, "")).join(",") + "]");

const localeCodes = ["ca", "es", "fr", "it", "zh", "ru", "pt"];
for (const [key, translations] of Object.entries(newEntries)) {
  if (!localeKeys.includes(key)) localeKeys.push(key);
  for (const code of localeCodes) {
    generatedLocales[code][key] = translations[code];
  }
}

localeKeys.sort((a, b) => a.localeCompare(b));

const serializedLocales = "export const generatedLocales = " + JSON.stringify(generatedLocales, null, 2) + ";\n";
const serializedKeys = "export const localeKeys = [\n" + localeKeys.map((k) => `  ${JSON.stringify(k)},`).join("\n") + "\n];\n";
fs.writeFileSync(filePath, "// Generated from generic visible PgVault UI text only.\n" + serializedLocales + serializedKeys);
console.log(`Added/updated ${Object.keys(newEntries).length} translation keys.`);
