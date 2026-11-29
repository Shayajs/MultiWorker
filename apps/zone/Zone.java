package mw.zone;

import io.netty.channel.Channel;
import io.netty.channel.ChannelHandlerContext;
import io.netty.channel.ChannelInboundHandlerAdapter;
import java.io.File;
import java.lang.reflect.Field;
import java.lang.reflect.Modifier;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.time.Duration;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.HashSet;
import java.util.IdentityHashMap;
import java.util.Iterator;
import java.util.Set;
import java.util.List;
import java.util.Locale;
import java.util.Map;
import java.util.UUID;
import org.bukkit.Bukkit;
import org.bukkit.FluidCollisionMode;
import org.bukkit.Material;
import org.bukkit.Tag;
import org.bukkit.Chunk;
import org.bukkit.Location;
import org.bukkit.World;
import org.bukkit.block.Block;
import org.bukkit.block.BlockFace;
import org.bukkit.block.data.Bisected;
import org.bukkit.block.data.BlockData;
import org.bukkit.block.data.Powerable;
import org.bukkit.block.data.type.Door;
import org.bukkit.configuration.file.YamlConfiguration;
import org.bukkit.entity.Entity;
import org.bukkit.entity.Minecart;
import org.bukkit.entity.Player;
import org.bukkit.event.Event;
import org.bukkit.event.EventHandler;
import org.bukkit.event.EventPriority;
import org.bukkit.event.Listener;
import org.bukkit.event.block.BlockBreakEvent;
import org.bukkit.event.block.BlockBurnEvent;
import org.bukkit.event.block.BlockExplodeEvent;
import org.bukkit.event.block.BlockFadeEvent;
import org.bukkit.event.block.BlockPistonExtendEvent;
import org.bukkit.event.block.BlockPistonRetractEvent;
import org.bukkit.event.block.BlockPlaceEvent;
import org.bukkit.event.entity.EntityChangeBlockEvent;
import org.bukkit.event.entity.EntityDeathEvent;
import org.bukkit.event.entity.EntityExplodeEvent;
import org.bukkit.event.entity.EntityTeleportEvent;
import org.bukkit.event.player.PlayerInteractEvent;
import org.bukkit.event.player.PlayerJoinEvent;
import org.bukkit.event.player.PlayerQuitEvent;
import org.bukkit.event.player.PlayerTeleportEvent;
import org.bukkit.event.vehicle.VehicleMoveEvent;
import org.bukkit.event.world.ChunkLoadEvent;
import org.bukkit.inventory.EquipmentSlot;
import org.bukkit.inventory.ItemStack;
import org.bukkit.plugin.java.JavaPlugin;

public final class Zone extends JavaPlugin implements Listener {
    private final Map<String, Long> cursor = new HashMap<>();
    private final Map<String, Long> hold = new HashMap<>();
    private final Map<String, Long> directUntil = new HashMap<>();
    private final Map<String, String> pending = new HashMap<>();
    private final Map<String, Pin> pins = new HashMap<>();
    private final Map<String, String> known = new HashMap<>();
    private final Map<String, Boolean> received = new HashMap<>();
    private final Map<String, Long> quiet = new HashMap<>();
    private final Set<String> plates = new HashSet<>();
    private final Map<UUID, Location> carts = new HashMap<>();
    private final Map<UUID, Integer> gestured = new HashMap<>();
    private final Map<UUID, Integer> handled = new HashMap<>();
    private final ThreadLocal<Boolean> applying = ThreadLocal.withInitial(() -> false);
    private HttpClient http;
    private volatile Process geyser;
    private volatile boolean running = true;
    private volatile boolean directOn;
    private volatile boolean pulling;
    private String base = "";
    private String token = "";
    private String self = "";

    @Override
    public void onEnable() {
        readLink();
        self = System.getProperty("bungeecordName", "");
        http = HttpClient.newBuilder().followRedirects(HttpClient.Redirect.NORMAL).connectTimeout(Duration.ofSeconds(2)).build();
        Bukkit.getPluginManager().registerEvents(this, this);
        for (Player player : Bukkit.getOnlinePlayers()) {
            listen(player);
        }
        Bukkit.getScheduler().runTaskTimer(this, this::keepDimensions, 40L, 40L);
        Bukkit.getScheduler().runTaskTimer(this, this::askModes, 40L, 10L);
        Bukkit.getScheduler().runTaskTimer(this, this::flushLot, 20L, 20L);
        Bukkit.getScheduler().runTaskTimer(this, this::flushDirect, 1L, 1L);
        Bukkit.getScheduler().runTaskTimer(this, this::keepAuthority, 1L, 1L);
        Bukkit.getScheduler().runTaskTimer(this, this::healDoors, 40L, 40L);
        Bukkit.getScheduler().runTaskTimer(this, this::collectAndPull, 60L, 40L);
        Bukkit.getScheduler().runTaskLaterAsynchronously(this, this::startGeyser, 40L);
        Bukkit.getScheduler().runTaskAsynchronously(this, this::directLoop);
        tuneServer();
        Bukkit.getScheduler().runTaskLater(this, this::refreshNear, 20L);
        getLogger().info("direct dans la simulation, lot jusqu a la vue");
    }

    @Override
    public void onDisable() {
        running = false;
        for (Player player : Bukkit.getOnlinePlayers()) {
            unlisten(player);
        }
        Process process = geyser;
        if (process != null) {
            process.destroyForcibly();
        }
    }

    private void tuneServer() {
        File root = getDataFolder().getParentFile().getParentFile();
        replaceOnce(new File(root, "purpur.yml"), "max-speed: 0.4", "max-speed: 0.8");
        replaceOnce(new File(getDataFolder().getParentFile(), "ViaVersion/config.yml"), "serverside-blockconnections: true", "serverside-blockconnections: false");
        for (World world : Bukkit.getWorlds()) {
            try {
                Object handle = world.getClass().getMethod("getHandle").invoke(world);
                Object purpur = handle.getClass().getField("purpurConfig").get(handle);
                purpur.getClass().getField("minecartMaxSpeed").setDouble(purpur, 0.8D);
            } catch (ReflectiveOperationException ignored) {
            }
        }
        try {
            Class<?> via = Class.forName("com.viaversion.viaversion.api.Via");
            Object config = via.getMethod("getConfig").invoke(null);
            Class<?> type = config.getClass();
            while (type != null) {
                try {
                    java.lang.reflect.Field field = type.getDeclaredField("serversideBlockConnections");
                    field.setAccessible(true);
                    field.setBoolean(config, false);
                    break;
                } catch (NoSuchFieldException missing) {
                    type = type.getSuperclass();
                }
            }
        } catch (ReflectiveOperationException ignored) {
        }
        getLogger().info("wagonnets a 0.8, liaisons de blocs laissees au client");
    }

    private void replaceOnce(File file, String from, String to) {
        try {
            if (!file.isFile()) {
                return;
            }
            String text = java.nio.file.Files.readString(file.toPath());
            String next = text.replace(from, to);
            if (!next.equals(text)) {
                java.nio.file.Files.writeString(file.toPath(), next);
            }
        } catch (java.io.IOException ignored) {
        }
    }

    private void refreshNear() {
        for (World world : Bukkit.getWorlds()) {
            for (Player player : world.getPlayers()) {
                if (!local(player)) {
                    continue;
                }
                int cx = player.getLocation().getBlockX() >> 4;
                int cz = player.getLocation().getBlockZ() >> 4;
                for (int dx = -8; dx <= 8; dx++) {
                    for (int dz = -8; dz <= 8; dz++) {
                        if (world.isChunkLoaded(cx + dx, cz + dz)) {
                            world.refreshChunk(cx + dx, cz + dz);
                        }
                    }
                }
            }
        }
    }

    private void readLink() {
        File link = new File(getDataFolder().getParentFile(), "MultiWorker/link.yml");
        if (link.isFile()) {
            YamlConfiguration yaml = YamlConfiguration.loadConfiguration(link);
            base = yaml.getString("base", "");
            token = yaml.getString("token", "");
            return;
        }
        reloadConfig();
        base = getConfig().getString("base", "");
        token = getConfig().getString("token", "");
    }

    @EventHandler(priority = EventPriority.LOWEST)
    public void ignoreOffHand(PlayerInteractEvent event) {
        if (event.getHand() != EquipmentSlot.OFF_HAND || event.getAction() != org.bukkit.event.block.Action.RIGHT_CLICK_BLOCK || event.getClickedBlock() == null) {
            return;
        }
        if (Tag.DOORS.isTagged(event.getClickedBlock().getType())) {
            event.setCancelled(true);
        }
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onUse(PlayerInteractEvent event) {
        org.bukkit.event.block.Action action = event.getAction();
        if (event.getClickedBlock() == null || !local(event.getPlayer())) {
            return;
        }
        if (action == org.bukkit.event.block.Action.PHYSICAL) {
            if (!Tag.PRESSURE_PLATES.isTagged(event.getClickedBlock().getType())) {
                return;
            }
        } else if (action != org.bukkit.event.block.Action.RIGHT_CLICK_BLOCK || event.getHand() != EquipmentSlot.HAND) {
            return;
        }
        Block block = event.getClickedBlock();
        if (action == org.bukkit.event.block.Action.RIGHT_CLICK_BLOCK && woodenDoor(block)) {
            event.setCancelled(true);
            event.setUseInteractedBlock(Event.Result.DENY);
            event.setUseItemInHand(Event.Result.DENY);
            handled.put(event.getPlayer().getUniqueId(), Bukkit.getCurrentTick());
            toggleDoor(block);
            return;
        }
        forget(block);
        String before = block.getBlockData().getAsString();
        long wait = block.getType() == Material.COMPOSTER ? 2L : 1L;
        Bukkit.getScheduler().runTaskLater(this, () -> publishUse(block, before), wait);
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onRide(VehicleMoveEvent event) {
        if (!(event.getVehicle() instanceof Minecart cart) || !localPassenger(cart) || applying.get()) {
            return;
        }
        carts.put(cart.getUniqueId(), event.getTo().clone());
    }

    @EventHandler(ignoreCancelled = true)
    public void onCartTeleport(EntityTeleportEvent event) {
        if (applying.get() || !(event.getEntity() instanceof Minecart cart) || !localPassenger(cart)) {
            return;
        }
        event.setCancelled(true);
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onPlace(BlockPlaceEvent event) {
        if (!local(event.getPlayer())) {
            return;
        }
        playerNote(event.getBlock(), event.getBlockPlaced().getBlockData().getAsString());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onBreak(BlockBreakEvent event) {
        if (!local(event.getPlayer())) {
            return;
        }
        playerNote(event.getBlock(), "minecraft:air");
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onExplode(BlockExplodeEvent event) {
        note(event.getBlock(), "minecraft:air");
        for (Block block : event.blockList()) {
            note(block, "minecraft:air");
        }
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onEntityExplode(EntityExplodeEvent event) {
        for (Block block : event.blockList()) {
            note(block, "minecraft:air");
        }
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onBurn(BlockBurnEvent event) {
        note(event.getBlock(), "minecraft:air");
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onFade(BlockFadeEvent event) {
        note(event.getBlock(), event.getNewState().getBlockData().getAsString());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onEntityChange(EntityChangeBlockEvent event) {
        note(event.getBlock(), event.getBlockData().getAsString());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onExtend(BlockPistonExtendEvent event) {
        watchPiston(event.getBlock(), event.getBlocks(), event.getDirection());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onRetract(BlockPistonRetractEvent event) {
        watchPiston(event.getBlock(), event.getBlocks(), event.getDirection());
    }

    @EventHandler(priority = EventPriority.MONITOR, ignoreCancelled = true)
    public void onDeath(EntityDeathEvent event) {
        if (event.getEntity() instanceof Player || applying.get()) {
            return;
        }
        org.bukkit.Location place = event.getEntity().getLocation();
        remember(place.getWorld().getName(), place.getBlockX(), place.getBlockY(), place.getBlockZ(), "death", event.getEntity().getUniqueId().toString());
    }

    @EventHandler
    public void onTeleport(PlayerTeleportEvent event) {
        if (!local(event.getPlayer()) || event.getTo() == null || event.getTo().getWorld() == null) {
            return;
        }
        hold.put(event.getTo().getWorld().getName(), System.currentTimeMillis() + 15000L);
    }

    @EventHandler
    public void onJoin(PlayerJoinEvent event) {
        Bukkit.getScheduler().runTask(this, () -> listen(event.getPlayer()));
    }

    @EventHandler
    public void onQuit(PlayerQuitEvent event) {
        unlisten(event.getPlayer());
        gestured.remove(event.getPlayer().getUniqueId());
        handled.remove(event.getPlayer().getUniqueId());
        if (!local(event.getPlayer())) {
            return;
        }
        Bukkit.getScheduler().runTaskLater(this, () -> {
            if (!anyLocal()) {
                Bukkit.dispatchCommand(Bukkit.getConsoleSender(), "save-all");
            }
        }, 20L);
    }

    @EventHandler
    public void onChunk(ChunkLoadEvent event) {
        Chunk chunk = event.getChunk();
        String world = chunk.getWorld().getName();
        String part = chunk.getX() + " " + chunk.getZ() + " " + cursor.getOrDefault(key(world, chunk.getX(), chunk.getZ()), 0L);
        Bukkit.getScheduler().runTaskLaterAsynchronously(this, () -> pull(world, List.of(part)), 1L);
    }

    private void watchPiston(Block piston, List<Block> blocks, BlockFace face) {
        List<Block> spots = new ArrayList<>();
        spots.add(piston);
        for (Block block : blocks) {
            spots.add(block);
            spots.add(block.getRelative(face));
        }
        Bukkit.getScheduler().runTaskLater(this, () -> {
            for (Block spot : spots) {
                Block now = spot.getWorld().getBlockAt(spot.getX(), spot.getY(), spot.getZ());
                note(now, now.getBlockData().getAsString());
            }
        }, 1L);
    }

    private void listen(Player player) {
        if (!serverOf(player).isEmpty()) {
            return;
        }
        try {
            Object handle = player.getClass().getMethod("getHandle").invoke(player);
            Channel channel = findChannel(handle);
            if (channel == null || channel.pipeline().get("mw-zone") != null) {
                return;
            }
            UUID id = player.getUniqueId();
            channel.pipeline().addBefore("packet_handler", "mw-zone", new ChannelInboundHandlerAdapter() {
                @Override
                public void channelRead(ChannelHandlerContext ctx, Object msg) throws Exception {
                    String type = msg.getClass().getSimpleName().toLowerCase();
                    if ((type.contains("useitem") || type.contains("blockplace")) && !offHand(msg)) {
                        Bukkit.getScheduler().runTask(Zone.this, () -> {
                            Player online = Bukkit.getPlayer(id);
                            if (online != null) {
                                missDoor(online);
                            }
                        });
                    }
                    super.channelRead(ctx, msg);
                }
            });
        } catch (Exception ignored) {
        }
    }

    private void unlisten(Player player) {
        try {
            Object handle = player.getClass().getMethod("getHandle").invoke(player);
            Channel channel = findChannel(handle);
            if (channel != null && channel.pipeline().get("mw-zone") != null) {
                channel.pipeline().remove("mw-zone");
            }
        } catch (Exception ignored) {
        }
    }

    private void missDoor(Player player) {
        if (!player.isOnline() || !serverOf(player).isEmpty()) {
            return;
        }
        int now = Bukkit.getCurrentTick();
        Integer done = handled.get(player.getUniqueId());
        if (done != null && now - done <= 1) {
            return;
        }
        Integer last = gestured.get(player.getUniqueId());
        if (last != null && now - last < 8) {
            return;
        }
        ItemStack held = player.getInventory().getItemInMainHand();
        Material type = held.getType();
        if (player.isSneaking() && type.isBlock() && type != Material.AIR) {
            return;
        }
        if (usesHand(type)) {
            return;
        }
        Block target = player.getTargetBlockExact(5, FluidCollisionMode.NEVER);
        if (target == null || !woodenDoor(target)) {
            return;
        }
        gestured.put(player.getUniqueId(), now);
        toggleDoor(target);
    }

    private boolean usesHand(Material type) {
        return type.isEdible() || type == Material.BOW || type == Material.CROSSBOW || type == Material.TRIDENT
                || type == Material.SHIELD || type == Material.SPYGLASS || type == Material.GOAT_HORN
                || type == Material.POTION || type == Material.SPLASH_POTION || type == Material.LINGERING_POTION
                || type == Material.HONEY_BOTTLE || type == Material.MILK_BUCKET;
    }

    private boolean offHand(Object packet) {
        Class<?> type = packet.getClass();
        while (type != null && !type.getName().startsWith("java.")) {
            for (Field field : type.getDeclaredFields()) {
                if (Modifier.isStatic(field.getModifiers())) {
                    continue;
                }
                field.setAccessible(true);
                try {
                    Object value = field.get(packet);
                    if (value instanceof Enum<?> hand && hand.getClass().getSimpleName().toLowerCase().contains("hand")) {
                        return hand.ordinal() == 1 || hand.name().toLowerCase().contains("off");
                    }
                } catch (IllegalAccessException ignored) {
                }
            }
            type = type.getSuperclass();
        }
        return false;
    }

    private Channel findChannel(Object start) throws IllegalAccessException {
        return dig(start, new IdentityHashMap<>(), 0);
    }

    private Channel dig(Object current, IdentityHashMap<Object, Boolean> visited, int depth) throws IllegalAccessException {
        if (current == null || depth > 4 || visited.put(current, Boolean.TRUE) != null) {
            return null;
        }
        if (current instanceof Channel channel) {
            return channel;
        }
        String typeName = current.getClass().getName();
        if (typeName.startsWith("java.") || typeName.startsWith("org.bukkit.")) {
            return null;
        }
        Class<?> type = current.getClass();
        while (type != null && !type.getName().startsWith("java.")) {
            for (Field field : type.getDeclaredFields()) {
                if (Modifier.isStatic(field.getModifiers())) {
                    continue;
                }
                field.setAccessible(true);
                Object value = field.get(current);
                if (value instanceof Channel channel) {
                    return channel;
                }
                if (value == null) {
                    continue;
                }
                String name = value.getClass().getName().toLowerCase();
                if (name.contains("connection") || name.contains("network") || name.contains("packet") || name.contains("netty")) {
                    Channel found = dig(value, visited, depth + 1);
                    if (found != null) {
                        return found;
                    }
                }
            }
            type = type.getSuperclass();
        }
        return null;
    }

    private boolean woodenDoor(Block block) {
        return Tag.DOORS.isTagged(block.getType()) && block.getType() != Material.IRON_DOOR;
    }

    private void toggleDoor(Block block) {
        if (!(block.getBlockData() instanceof Door door)) {
            return;
        }
        boolean open = !door.isOpen();
        applying.set(true);
        try {
            writeDoor(block, open);
            Block vertical = otherHalf(block, door);
            if (vertical != null) {
                writeDoor(vertical, open);
            }
        } finally {
            applying.set(false);
        }
        own(block, block.getBlockData().getAsString(), 8000L);
        ensureMate(block);
    }

    private void ensureMate(Block block) {
        if (!(block.getBlockData() instanceof Door door)) {
            return;
        }
        Block other = block.getRelative(door.getHalf() == Door.Half.BOTTOM ? BlockFace.UP : BlockFace.DOWN);
        if (other.getType() != Material.AIR && other.getType() != block.getType()) {
            return;
        }
        Door mate = other.getBlockData() instanceof Door existing ? existing : (Door) Bukkit.createBlockData(block.getType());
        Door.Half half = door.getHalf() == Door.Half.BOTTOM ? Door.Half.TOP : Door.Half.BOTTOM;
        if (other.getType() == block.getType() && mate.getHalf() == half && mate.isOpen() == door.isOpen()
                && mate.getFacing() == door.getFacing() && mate.getHinge() == door.getHinge() && mate.isPowered() == door.isPowered()) {
            return;
        }
        mate.setHalf(half);
        mate.setFacing(door.getFacing());
        mate.setHinge(door.getHinge());
        mate.setOpen(door.isOpen());
        mate.setPowered(door.isPowered());
        applying.set(true);
        try {
            other.setBlockData(mate, false);
        } finally {
            applying.set(false);
        }
        own(other, other.getBlockData().getAsString(), 8000L);
    }

    private void healDoors() {
        for (Player player : Bukkit.getOnlinePlayers()) {
            if (!local(player)) {
                continue;
            }
            Location at = player.getLocation();
            World world = at.getWorld();
            int x0 = at.getBlockX();
            int y0 = at.getBlockY();
            int z0 = at.getBlockZ();
            for (int x = x0 - 4; x <= x0 + 4; x++) {
                for (int y = y0 - 2; y <= y0 + 3; y++) {
                    for (int z = z0 - 4; z <= z0 + 4; z++) {
                        Block block = world.getBlockAt(x, y, z);
                        if (block.getBlockData() instanceof Door door && door.getHalf() == Door.Half.BOTTOM) {
                            ensureMate(block);
                        }
                    }
                }
            }
        }
    }

    private void writeDoor(Block block, boolean open) {
        if (!(block.getBlockData() instanceof Door door)) {
            return;
        }
        door.setOpen(open);
        block.setBlockData(door, false);
    }

    private void publishUse(Block block, String before) {
        Block now = block.getWorld().getBlockAt(block.getX(), block.getY(), block.getZ());
        if (now.getBlockData() instanceof Door) {
            return;
        }
        if (Tag.PRESSURE_PLATES.isTagged(now.getType())) {
            playerNote(now, now.getBlockData().getAsString());
            watchPlate(now);
            return;
        }
        if (now.getType() == Material.COMPOSTER) {
            own(now, now.getBlockData().getAsString(), 3000L);
            return;
        }
        shareUse(now, before);
        if (now.getBlockData() instanceof Bisected bisected && stays(now.getType())) {
            Block other = now.getRelative(bisected.getHalf() == Bisected.Half.TOP ? BlockFace.DOWN : BlockFace.UP);
            own(other, other.getBlockData().getAsString());
        }
    }

    private void ownDoor(Block block) {
        if (!(block.getBlockData() instanceof Door door)) {
            return;
        }
        own(block, block.getBlockData().getAsString());
        Block vertical = otherHalf(block, door);
        if (vertical != null) {
            own(vertical, vertical.getBlockData().getAsString());
        }
    }

    private Block otherHalf(Block block, Door door) {
        Block other = block.getRelative(door.getHalf() == Door.Half.TOP ? BlockFace.DOWN : BlockFace.UP);
        if (other.getType() != block.getType() || !(other.getBlockData() instanceof Door)) {
            return null;
        }
        return other;
    }

    private void shareUse(Block block, String before) {
        String data = block.getBlockData().getAsString();
        if (data.equals(before)) {
            return;
        }
        if (stays(block.getType())) {
            own(block, data);
            return;
        }
        playerNote(block, data);
        if (Tag.BUTTONS.isTagged(block.getType())) {
            Bukkit.getScheduler().runTaskLater(this, () -> playerNote(block.getWorld().getBlockAt(block.getX(), block.getY(), block.getZ()), block.getWorld().getBlockAt(block.getX(), block.getY(), block.getZ()).getBlockData().getAsString()), 30L);
        }
    }

    private boolean stays(Material type) {
        return Tag.DOORS.isTagged(type) || Tag.TRAPDOORS.isTagged(type) || Tag.FENCE_GATES.isTagged(type) || type == Material.LEVER;
    }

    private boolean handOnly(Material type) {
        return stays(type) || Tag.PRESSURE_PLATES.isTagged(type) || Tag.BUTTONS.isTagged(type) || type == Material.COMPOSTER;
    }

    private void own(Block block, String data) {
        own(block, data, 8000L);
    }

    private void own(Block block, String data, long millis) {
        String key = blockKey(block.getWorld().getName(), block.getX(), block.getY(), block.getZ());
        quiet.remove(key);
        pins.put(key, new Pin(data, System.currentTimeMillis() + millis));
        playerNote(block, data);
    }

    private void forget(Block block) {
        String key = blockKey(block.getWorld().getName(), block.getX(), block.getY(), block.getZ());
        pins.remove(key);
        quiet(block, 1500L);
        if (block.getBlockData() instanceof Door door) {
            Block vertical = otherHalf(block, door);
            if (vertical != null) {
                pins.remove(blockKey(vertical.getWorld().getName(), vertical.getX(), vertical.getY(), vertical.getZ()));
                quiet(vertical, 1500L);
            }
        }
    }

    private void quiet(Block block, long millis) {
        quiet.put(blockKey(block.getWorld().getName(), block.getX(), block.getY(), block.getZ()), System.currentTimeMillis() + millis);
    }

    private void watchPlate(Block block) {
        String key = blockKey(block.getWorld().getName(), block.getX(), block.getY(), block.getZ());
        if (!plates.add(key)) {
            quiet(block, 1000L);
            return;
        }
        Bukkit.getScheduler().runTaskTimer(this, task -> {
            Block now = block.getWorld().getBlockAt(block.getX(), block.getY(), block.getZ());
            if (!(now.getBlockData() instanceof Powerable power) || !power.isPowered()) {
                plates.remove(key);
                quiet.remove(key);
                playerNote(now, now.getBlockData().getAsString());
                task.cancel();
                return;
            }
            quiet(now, 1000L);
        }, 5L, 5L);
    }

    private void keepAuthority() {
        long now = System.currentTimeMillis();
        quiet.entrySet().removeIf(entry -> entry.getValue() < now);
        applying.set(true);
        List<Block> doors = new ArrayList<>();
        try {
            Iterator<Map.Entry<String, Pin>> pinsLeft = pins.entrySet().iterator();
            while (pinsLeft.hasNext()) {
                Map.Entry<String, Pin> entry = pinsLeft.next();
                if (entry.getValue().until < now) {
                    pinsLeft.remove();
                    continue;
                }
                String[] fields = entry.getKey().split(":");
                if (fields.length != 4) {
                    pinsLeft.remove();
                    continue;
                }
                World world = Bukkit.getWorld(fields[0]);
                if (world == null) {
                    continue;
                }
                Block block = world.getBlockAt(Integer.parseInt(fields[1]), Integer.parseInt(fields[2]), Integer.parseInt(fields[3]));
                if (!block.getBlockData().getAsString().equals(entry.getValue().data)) {
                    block.setBlockData(Bukkit.createBlockData(entry.getValue().data), false);
                }
                if (block.getBlockData() instanceof Door) {
                    doors.add(block);
                }
            }
        } catch (IllegalArgumentException ignored) {
        } finally {
            applying.set(false);
        }
        for (Block door : doors) {
            ensureMate(door);
        }
        boolean tell = Bukkit.getCurrentTick() % 5 == 0;
        Iterator<Map.Entry<UUID, Location>> riding = carts.entrySet().iterator();
        while (riding.hasNext()) {
            Map.Entry<UUID, Location> entry = riding.next();
            Entity entity = Bukkit.getEntity(entry.getKey());
            if (!(entity instanceof Minecart cart) || !localPassenger(cart)) {
                riding.remove();
                continue;
            }
            Location kept = entry.getValue();
            Location current = cart.getLocation();
            if (kept.getWorld() != null && kept.getWorld().equals(current.getWorld()) && current.distanceSquared(kept) > 0.35D) {
                applying.set(true);
                cart.teleport(kept);
                applying.set(false);
            } else {
                entry.setValue(current.clone());
                kept = entry.getValue();
            }
            if (tell) {
                remember(kept.getWorld().getName(), kept.getBlockX(), kept.getBlockY(), kept.getBlockZ(), "cart",
                        cart.getUniqueId() + " " + String.format(Locale.US, "%.3f %.3f %.3f %.1f %.1f", kept.getX(), kept.getY(), kept.getZ(), kept.getYaw(), kept.getPitch()));
            }
        }
    }

    private boolean localPassenger(Minecart cart) {
        for (Entity passenger : cart.getPassengers()) {
            if (passenger instanceof Player player && local(player)) {
                return true;
            }
        }
        return false;
    }

    private void note(Block block, String payload) {
        sendState(block, payload, false);
    }

    private void playerNote(Block block, String payload) {
        sendState(block, payload, true);
    }

    private void sendState(Block block, String payload, boolean player) {
        if (applying.get()) {
            return;
        }
        String key = blockKey(block.getWorld().getName(), block.getX(), block.getY(), block.getZ());
        if (payload.equals(known.get(key))) {
            return;
        }
        if (!player && (Boolean.TRUE.equals(received.get(key)) || handOnly(block.getType()))) {
            return;
        }
        known.put(key, payload);
        received.remove(key);
        remember(block.getWorld().getName(), block.getX(), block.getY(), block.getZ(), "block", payload);
    }

    private void accept(String world, int x, int y, int z, String data) {
        String key = blockKey(world, x, y, z);
        known.put(key, data);
        received.put(key, true);
    }

    private void remember(String world, int x, int y, int z, String kind, String payload) {
        if (base.isEmpty() || token.isEmpty()) {
            return;
        }
        pending.put(world + "\t" + x + "\t" + y + "\t" + z + "\t" + kind, payload);
    }

    private void flushDirect() {
        if (directOn && !pending.isEmpty()) {
            flushNow();
        }
    }

    private void flushLot() {
        if (!directOn && !pending.isEmpty()) {
            flushNow();
        }
    }

    private void flushNow() {
        if (pending.isEmpty()) {
            return;
        }
        Map<String, String> batch = new HashMap<>(pending);
        pending.clear();
        Bukkit.getScheduler().runTaskAsynchronously(this, () -> postBatch(batch));
    }

    private void postBatch(Map<String, String> batch) {
        StringBuilder body = new StringBuilder();
        body.append("{\"from\":\"").append(escape(self)).append("\",\"blocks\":[");
        boolean first = true;
        int count = 0;
        for (Map.Entry<String, String> entry : batch.entrySet()) {
            String[] fields = entry.getKey().split("\t");
            if (fields.length != 5) {
                continue;
            }
            if (!first) {
                body.append(',');
            }
            first = false;
            body.append("{\"world\":\"").append(escape(fields[0]))
                    .append("\",\"x\":").append(fields[1])
                    .append(",\"y\":").append(fields[2])
                    .append(",\"z\":").append(fields[3])
                    .append(",\"kind\":\"").append(escape(fields[4]))
                    .append("\",\"payload\":\"").append(escape(entry.getValue())).append("\"}");
            count++;
            if (count >= 2000) {
                break;
            }
        }
        body.append("]}");
        if (count == 0) {
            return;
        }
        send(base + "/events/batch", body.toString(), Duration.ofSeconds(3));
    }

    private void askModes() {
        if (base.isEmpty() || token.isEmpty() || self.isEmpty()) {
            return;
        }
        Map<String, String> modes = new HashMap<>();
        long now = System.currentTimeMillis();
        for (Player remote : Bukkit.getOnlinePlayers()) {
            if (local(remote)) {
                continue;
            }
            String server = serverOf(remote);
            if (server.isEmpty() || server.equalsIgnoreCase(self)) {
                continue;
            }
            boolean inside = false;
            for (Player mine : Bukkit.getOnlinePlayers()) {
                if (!local(mine) || !mine.getWorld().equals(remote.getWorld())) {
                    continue;
                }
                int sim = mine.getWorld().getSimulationDistance();
                int dx = Math.abs((mine.getLocation().getBlockX() >> 4) - (remote.getLocation().getBlockX() >> 4));
                int dz = Math.abs((mine.getLocation().getBlockZ() >> 4) - (remote.getLocation().getBlockZ() >> 4));
                if (Math.max(dx, dz) <= sim) {
                    inside = true;
                    break;
                }
            }
            if (inside) {
                directUntil.put(server, now + 4000L);
                modes.put(server, "direct");
            } else if (directUntil.getOrDefault(server, 0L) > now) {
                modes.put(server, "direct");
            } else {
                modes.put(server, "lot");
            }
        }
        Bukkit.getScheduler().runTaskAsynchronously(this, () -> {
            for (Map.Entry<String, String> entry : modes.entrySet()) {
                send(base + "/zone/mode", "{\"me\":\"" + escape(self) + "\",\"peer\":\"" + escape(entry.getKey()) + "\",\"mode\":\"" + entry.getValue() + "\"}", Duration.ofSeconds(2));
            }
            directOn = !send(base + "/zone/mode?me=" + escape(self), "", Duration.ofSeconds(2)).isEmpty();
        });
    }

    private void collectAndPull() {
        if (pulling || base.isEmpty() || token.isEmpty()) {
            return;
        }
        Map<String, List<String>> worlds = new HashMap<>();
        for (World world : Bukkit.getWorlds()) {
            List<Player> locals = new ArrayList<>();
            for (Player player : world.getPlayers()) {
                if (local(player)) {
                    locals.add(player);
                }
            }
            if (locals.isEmpty()) {
                continue;
            }
            int view = world.getViewDistance();
            List<String> parts = new ArrayList<>();
            for (Chunk chunk : world.getLoadedChunks()) {
                boolean near = false;
                for (Player player : locals) {
                    int dx = Math.abs(chunk.getX() - (player.getLocation().getBlockX() >> 4));
                    int dz = Math.abs(chunk.getZ() - (player.getLocation().getBlockZ() >> 4));
                    if (Math.max(dx, dz) <= view) {
                        near = true;
                        break;
                    }
                }
                if (!near) {
                    continue;
                }
                parts.add(chunk.getX() + " " + chunk.getZ() + " " + cursor.getOrDefault(key(world.getName(), chunk.getX(), chunk.getZ()), 0L));
            }
            if (!parts.isEmpty()) {
                worlds.put(world.getName(), parts);
            }
        }
        if (worlds.isEmpty()) {
            return;
        }
        pulling = true;
        Bukkit.getScheduler().runTaskAsynchronously(this, () -> {
            try {
                for (Map.Entry<String, List<String>> entry : worlds.entrySet()) {
                    List<String> parts = entry.getValue();
                    for (int i = 0; i < parts.size(); i += 80) {
                        pull(entry.getKey(), parts.subList(i, Math.min(i + 80, parts.size())));
                    }
                }
            } finally {
                pulling = false;
            }
        });
    }

    private void pull(String world, List<String> parts) {
        if (base.isEmpty() || token.isEmpty() || parts.isEmpty()) {
            return;
        }
        StringBuilder body = new StringBuilder();
        body.append("{\"world\":\"").append(escape(world)).append("\",\"chunks\":[");
        boolean first = true;
        for (String part : parts) {
            String[] fields = part.split(" ");
            if (fields.length != 3) {
                continue;
            }
            if (!first) {
                body.append(',');
            }
            first = false;
            body.append("{\"cx\":").append(fields[0]).append(",\"cz\":").append(fields[1]).append(",\"after\":").append(fields[2]).append('}');
        }
        body.append("]}");
        String text = send(base + "/events/pull", body.toString(), Duration.ofSeconds(4));
        if (!text.isEmpty()) {
            Bukkit.getScheduler().runTask(this, () -> apply(world, text));
        }
    }

    private void directLoop() {
        while (running) {
            if (base.isEmpty() || token.isEmpty() || self.isEmpty()) {
                pause();
                continue;
            }
            String text = send(base + "/zone/direct", "{\"me\":\"" + escape(self) + "\"}", Duration.ofSeconds(25));
            if (!text.isEmpty()) {
                Bukkit.getScheduler().runTask(this, () -> applyDirect(text));
            }
        }
    }

    private void applyDirect(String body) {
        applying.set(true);
        try {
            for (String line : body.split("\n")) {
                String[] fields = line.split("\t", -1);
                if (fields.length < 9) {
                    continue;
                }
                applyChange(fields[0], fields[1], fields[2], fields[3], fields[4], fields[5], fields[6], fields[7], fields[8]);
            }
        } finally {
            applying.set(false);
        }
    }

    private void apply(String worldName, String body) {
        applying.set(true);
        try {
            for (String line : body.split("\n")) {
                String[] fields = line.split("\t", -1);
                if (fields.length < 8) {
                    continue;
                }
                applyChange(worldName, fields[0], fields[1], fields[2], fields[3], fields[4], fields[5], fields[6], fields[7]);
            }
        } finally {
            applying.set(false);
        }
    }

    private void applyChange(String worldName, String cxText, String czText, String idText, String kind, String xText, String yText, String zText, String payload) {
        World world = Bukkit.getWorld(worldName);
        if (world == null) {
            return;
        }
        try {
            int cx = Integer.parseInt(cxText);
            int cz = Integer.parseInt(czText);
            long id = Long.parseLong(idText);
            cursor.put(key(worldName, cx, cz), Math.max(cursor.getOrDefault(key(worldName, cx, cz), 0L), id));
            if ("cart".equals(kind)) {
                followCart(world, payload);
                return;
            }
            if ("death".equals(kind)) {
                Entity entity = world.getEntity(UUID.fromString(payload));
                if (entity != null && !(entity instanceof Player)) {
                    entity.remove();
                }
                return;
            }
            int x = Integer.parseInt(xText);
            int y = Integer.parseInt(yText);
            int z = Integer.parseInt(zText);
            if (y < world.getMinHeight() || y > world.getMaxHeight()) {
                return;
            }
            String spot = blockKey(worldName, x, y, z);
            long now = System.currentTimeMillis();
            Long until = quiet.get(spot);
            if (until != null && until > now) {
                return;
            }
            Pin pin = pins.get(spot);
            if (pin != null && pin.until > now && !pin.data.equals(payload)) {
                return;
            }
            Block block = world.getBlockAt(x, y, z);
            BlockData data = Bukkit.createBlockData(payload);
            if (!block.getBlockData().equals(data)) {
                block.setBlockData(data, false);
            }
            accept(worldName, x, y, z, payload);
            if (data instanceof Door) {
                ensureMate(block);
            }
        } catch (IllegalArgumentException ignored) {
        }
    }

    private String send(String url, String body, Duration timeout) {
        try {
            HttpRequest.Builder builder = HttpRequest.newBuilder(URI.create(url))
                    .header("X-Worker-Token", token)
                    .timeout(timeout);
            if (body.isEmpty() && !url.contains("/zone/mode?")) {
                builder.POST(HttpRequest.BodyPublishers.noBody());
            } else if (url.contains("/zone/mode?")) {
                builder.GET();
            } else {
                builder.header("Content-Type", "application/json");
                builder.POST(HttpRequest.BodyPublishers.ofString(body));
            }
            HttpResponse<String> response = http.send(builder.build(), HttpResponse.BodyHandlers.ofString());
            if (response.statusCode() >= 300) {
                return "";
            }
            return response.body() == null ? "" : response.body();
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            return "";
        } catch (Exception ignored) {
            return "";
        }
    }

    private void pause() {
        try {
            Thread.sleep(1000L);
        } catch (InterruptedException interrupted) {
            Thread.currentThread().interrupt();
            running = false;
        }
    }

    private String serverOf(Player player) {
        try {
            Object handle = player.getClass().getMethod("getHandle").invoke(player);
            Object connection = handle.getClass().getField("externalServerConnection").get(handle);
            if (connection == null) {
                return "";
            }
            Object server = connection.getClass().getField("externalServer").get(connection);
            if (server == null) {
                return "";
            }
            Object name = server.getClass().getMethod("getName").invoke(server);
            return name == null ? "" : name.toString();
        } catch (ReflectiveOperationException ignored) {
            return "";
        }
    }

    private void startGeyser() {
        try {
            File dir = new File(getDataFolder(), "geyser");
            if (!dir.isDirectory() && !dir.mkdirs()) {
                return;
            }
            File jar = new File(getDataFolder(), "Geyser.jar");
            if (!jar.isFile() || jar.length() < 1_000_000L) {
                HttpRequest request = HttpRequest.newBuilder(URI.create("https://download.geysermc.org/v2/projects/geyser/versions/latest/builds/latest/downloads/standalone"))
                        .timeout(Duration.ofMinutes(2))
                        .GET()
                        .build();
                HttpResponse<java.nio.file.Path> response = http.send(request, HttpResponse.BodyHandlers.ofFile(jar.toPath()));
                if (response.statusCode() != 200) {
                    getLogger().warning("Geyser non telecharge");
                    return;
                }
            }
            File key = new File(getDataFolder().getParentFile(), "floodgate/key.pem");
            if (!key.isFile()) {
                getLogger().warning("Floodgate n a pas encore de cle");
                return;
            }
            int port = Bukkit.getPort();
            String path = key.getAbsolutePath().replace("\\", "\\\\");
            String config = "bedrock:\n  address: 0.0.0.0\n  port: 19132\n  clone-remote-port: false\n  transport: nethernet\njava:\n  address: 127.0.0.1\n  port: " + port + "\n  auth-type: floodgate\nadvanced:\n  floodgate-key-file: \"" + path + "\"\n";
            java.nio.file.Files.writeString(new File(dir, "config.yml").toPath(), config);
            String bin = System.getProperty("java.home") + File.separator + "bin" + File.separator + (System.getProperty("os.name", "").toLowerCase().contains("win") ? "java.exe" : "java");
            ProcessBuilder builder = new ProcessBuilder(bin, "-jar", jar.getAbsolutePath(), "--nogui");
            builder.directory(dir);
            builder.redirectErrorStream(true);
            builder.redirectOutput(ProcessBuilder.Redirect.DISCARD);
            geyser = builder.start();
            getLogger().info("Bedrock sur le port 19132, vers le serveur local " + port);
        } catch (Exception error) {
            getLogger().warning("proxy Bedrock: " + error.getMessage());
        }
    }

    private void keepDimensions() {
        for (World world : Bukkit.getWorlds()) {
            if (world.getEnvironment() == World.Environment.NORMAL) {
                continue;
            }
            boolean present = false;
            for (Player player : world.getPlayers()) {
                if (local(player)) {
                    present = true;
                    break;
                }
            }
            Long until = hold.get(world.getName());
            if (present) {
                try {
                    if (world.getViewDistance() != 6) {
                        world.setViewDistance(6);
                    }
                    if (world.getSimulationDistance() != 4) {
                        world.setSimulationDistance(4);
                    }
                } catch (IllegalArgumentException ignored) {
                }
                continue;
            }
            if (until != null && until > System.currentTimeMillis()) {
                continue;
            }
            Chunk[] chunks = world.getLoadedChunks();
            int budget = 40;
            for (Chunk chunk : chunks) {
                if (budget-- <= 0) {
                    break;
                }
                world.unloadChunk(chunk.getX(), chunk.getZ(), true);
            }
        }
    }

    private boolean anyLocal() {
        for (Player player : Bukkit.getOnlinePlayers()) {
            if (local(player)) {
                return true;
            }
        }
        return false;
    }

    private boolean local(Player player) {
        if (player.getAddress() == null || player.getAddress().getAddress() == null) {
            return false;
        }
        String host = player.getAddress().getAddress().getHostAddress();
        return "127.0.0.1".equals(host) || "0:0:0:0:0:0:0:1".equals(host);
    }

    private void followCart(World world, String payload) {
        String[] fields = payload.split(" ");
        if (fields.length < 6) {
            return;
        }
        Entity entity = world.getEntity(UUID.fromString(fields[0]));
        if (!(entity instanceof Minecart cart) || localPassenger(cart)) {
            return;
        }
        Location to = new Location(world, Double.parseDouble(fields[1]), Double.parseDouble(fields[2]), Double.parseDouble(fields[3]), Float.parseFloat(fields[4]), Float.parseFloat(fields[5]));
        cart.teleport(to);
    }

    private String key(String world, int cx, int cz) {
        return world + ":" + cx + ":" + cz;
    }

    private String blockKey(String world, int x, int y, int z) {
        return world + ":" + x + ":" + y + ":" + z;
    }

    private static final class Pin {
        private final String data;
        private final long until;

        private Pin(String data, long until) {
            this.data = data;
            this.until = until;
        }
    }

    private String escape(String value) {
        if (value == null) {
            return "";
        }
        return value.replace("\\", "\\\\").replace("\"", "\\\"").replace("\n", "").replace("\t", " ");
    }
}
