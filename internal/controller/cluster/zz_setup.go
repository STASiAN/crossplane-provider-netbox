// SPDX-FileCopyrightText: 2024 The Crossplane Authors <https://crossplane.io>
//
// SPDX-License-Identifier: Apache-2.0

package controller

import (
	ctrl "sigs.k8s.io/controller-runtime"

	"github.com/crossplane/upjet/v2/pkg/controller"

	aggregate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/aggregate"
	asn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/asn"
	asnrange "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/asnrange"
	availableasn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/availableasn"
	availableipaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/availableipaddress"
	availableprefix "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/availableprefix"
	availablevlan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/availablevlan"
	cable "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/cable"
	cablebundle "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/cablebundle"
	circuit "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuit"
	circuitgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuitgroup"
	circuitgroupassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuitgroupassignment"
	circuitprovider "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuitprovider"
	circuitprovideraccount "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuitprovideraccount"
	circuitprovidernetwork "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuitprovidernetwork"
	circuittermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuittermination"
	circuittype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/circuittype"
	cluster "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/cluster"
	clustergroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/clustergroup"
	clustertype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/clustertype"
	configcontext "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/configcontext"
	configcontextprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/configcontextprofile"
	configtemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/configtemplate"
	consoleporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/consoleporttemplate"
	consoleserverporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/consoleserverporttemplate"
	contact "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/contact"
	contactassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/contactassignment"
	contactgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/contactgroup"
	contactrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/contactrole"
	customfield "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/customfield"
	customfieldchoiceset "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/customfieldchoiceset"
	customlink "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/customlink"
	datasource "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/datasource"
	device "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/device"
	devicebay "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicebay"
	devicebaytemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicebaytemplate"
	deviceconsoleport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/deviceconsoleport"
	deviceconsoleserverport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/deviceconsoleserverport"
	devicefrontport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicefrontport"
	deviceinterface "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/deviceinterface"
	deviceinterfaceprimarymacaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/deviceinterfaceprimarymacaddress"
	devicemodulebay "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicemodulebay"
	deviceoobip "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/deviceoobip"
	devicepoweroutlet "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicepoweroutlet"
	devicepowerport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicepowerport"
	devicerearport "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicerearport"
	devicerole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicerole"
	devicetag "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicetag"
	devicetype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/devicetype"
	eventrule "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/eventrule"
	exporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/exporttemplate"
	fhrpgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/fhrpgroup"
	fhrpgroupassignment "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/fhrpgroupassignment"
	frontporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/frontporttemplate"
	group "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/group"
	ikepolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ikepolicy"
	ikeproposal "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ikeproposal"
	interfacetemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/interfacetemplate"
	inventoryitem "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/inventoryitem"
	inventoryitemrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/inventoryitemrole"
	inventoryitemtemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/inventoryitemtemplate"
	ipaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ipaddress"
	ipamrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ipamrole"
	iprange "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/iprange"
	ipsecpolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ipsecpolicy"
	ipsecprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ipsecprofile"
	ipsecproposal "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ipsecproposal"
	l2vpn "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/l2vpn"
	l2vpntermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/l2vpntermination"
	location "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/location"
	macaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/macaddress"
	manufacturer "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/manufacturer"
	module "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/module"
	modulebaytemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/modulebaytemplate"
	moduletype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/moduletype"
	moduletypeprofile "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/moduletypeprofile"
	notificationgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/notificationgroup"
	owner "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/owner"
	ownergroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/ownergroup"
	permission "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/permission"
	platform "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/platform"
	powerfeed "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/powerfeed"
	poweroutlettemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/poweroutlettemplate"
	powerpanel "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/powerpanel"
	powerporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/powerporttemplate"
	prefix "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/prefix"
	primaryip "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/primaryip"
	rack "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rack"
	rackgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rackgroup"
	rackreservation "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rackreservation"
	rackrole "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rackrole"
	racktype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/racktype"
	rearporttemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rearporttemplate"
	region "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/region"
	rir "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/rir"
	routetarget "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/routetarget"
	service "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/service"
	servicetemplate "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/servicetemplate"
	site "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/site"
	sitegroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/sitegroup"
	tag "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/tag"
	tenant "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/tenant"
	tenantgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/tenantgroup"
	token "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/token"
	user "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/user"
	virtualchassis "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualchassis"
	virtualchassismaster "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualchassismaster"
	virtualcircuit "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualcircuit"
	virtualcircuittermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualcircuittermination"
	virtualcircuittype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualcircuittype"
	virtualdevicecontext "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualdevicecontext"
	virtualdisk "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualdisk"
	virtualmachine "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualmachine"
	virtualmachineinterface "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualmachineinterface"
	virtualmachineinterfaceprimarymacaddress "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualmachineinterfaceprimarymacaddress"
	virtualmachinetype "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/virtualmachinetype"
	vlan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vlan"
	vlangroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vlangroup"
	vlantranslationpolicy "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vlantranslationpolicy"
	vlantranslationrule "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vlantranslationrule"
	vpntunnel "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vpntunnel"
	vpntunnelgroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vpntunnelgroup"
	vpntunneltermination "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vpntunneltermination"
	vrf "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/vrf"
	webhook "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/webhook"
	wirelesslan "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/wirelesslan"
	wirelesslangroup "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/wirelesslangroup"
	wirelesslink "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/netbox/wirelesslink"
	providerconfig "github.com/STASiAN/crossplane-provider-netbox/internal/controller/cluster/providerconfig"
)

// Setup creates all controllers with the supplied logger and adds them to
// the supplied manager.
func Setup(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aggregate.Setup,
		asn.Setup,
		asnrange.Setup,
		availableasn.Setup,
		availableipaddress.Setup,
		availableprefix.Setup,
		availablevlan.Setup,
		cable.Setup,
		cablebundle.Setup,
		circuit.Setup,
		circuitgroup.Setup,
		circuitgroupassignment.Setup,
		circuitprovider.Setup,
		circuitprovideraccount.Setup,
		circuitprovidernetwork.Setup,
		circuittermination.Setup,
		circuittype.Setup,
		cluster.Setup,
		clustergroup.Setup,
		clustertype.Setup,
		configcontext.Setup,
		configcontextprofile.Setup,
		configtemplate.Setup,
		consoleporttemplate.Setup,
		consoleserverporttemplate.Setup,
		contact.Setup,
		contactassignment.Setup,
		contactgroup.Setup,
		contactrole.Setup,
		customfield.Setup,
		customfieldchoiceset.Setup,
		customlink.Setup,
		datasource.Setup,
		device.Setup,
		devicebay.Setup,
		devicebaytemplate.Setup,
		deviceconsoleport.Setup,
		deviceconsoleserverport.Setup,
		devicefrontport.Setup,
		deviceinterface.Setup,
		deviceinterfaceprimarymacaddress.Setup,
		devicemodulebay.Setup,
		deviceoobip.Setup,
		devicepoweroutlet.Setup,
		devicepowerport.Setup,
		devicerearport.Setup,
		devicerole.Setup,
		devicetag.Setup,
		devicetype.Setup,
		eventrule.Setup,
		exporttemplate.Setup,
		fhrpgroup.Setup,
		fhrpgroupassignment.Setup,
		frontporttemplate.Setup,
		group.Setup,
		ikepolicy.Setup,
		ikeproposal.Setup,
		interfacetemplate.Setup,
		inventoryitem.Setup,
		inventoryitemrole.Setup,
		inventoryitemtemplate.Setup,
		ipaddress.Setup,
		ipamrole.Setup,
		iprange.Setup,
		ipsecpolicy.Setup,
		ipsecprofile.Setup,
		ipsecproposal.Setup,
		l2vpn.Setup,
		l2vpntermination.Setup,
		location.Setup,
		macaddress.Setup,
		manufacturer.Setup,
		module.Setup,
		modulebaytemplate.Setup,
		moduletype.Setup,
		moduletypeprofile.Setup,
		notificationgroup.Setup,
		owner.Setup,
		ownergroup.Setup,
		permission.Setup,
		platform.Setup,
		powerfeed.Setup,
		poweroutlettemplate.Setup,
		powerpanel.Setup,
		powerporttemplate.Setup,
		prefix.Setup,
		primaryip.Setup,
		rack.Setup,
		rackgroup.Setup,
		rackreservation.Setup,
		rackrole.Setup,
		racktype.Setup,
		rearporttemplate.Setup,
		region.Setup,
		rir.Setup,
		routetarget.Setup,
		service.Setup,
		servicetemplate.Setup,
		site.Setup,
		sitegroup.Setup,
		tag.Setup,
		tenant.Setup,
		tenantgroup.Setup,
		token.Setup,
		user.Setup,
		virtualchassis.Setup,
		virtualchassismaster.Setup,
		virtualcircuit.Setup,
		virtualcircuittermination.Setup,
		virtualcircuittype.Setup,
		virtualdevicecontext.Setup,
		virtualdisk.Setup,
		virtualmachine.Setup,
		virtualmachineinterface.Setup,
		virtualmachineinterfaceprimarymacaddress.Setup,
		virtualmachinetype.Setup,
		vlan.Setup,
		vlangroup.Setup,
		vlantranslationpolicy.Setup,
		vlantranslationrule.Setup,
		vpntunnel.Setup,
		vpntunnelgroup.Setup,
		vpntunneltermination.Setup,
		vrf.Setup,
		webhook.Setup,
		wirelesslan.Setup,
		wirelesslangroup.Setup,
		wirelesslink.Setup,
		providerconfig.Setup,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupGated creates all controllers with the supplied logger and adds them to
// the supplied manager gated.
func SetupGated(mgr ctrl.Manager, o controller.Options) error {
	for _, setup := range []func(ctrl.Manager, controller.Options) error{
		aggregate.SetupGated,
		asn.SetupGated,
		asnrange.SetupGated,
		availableasn.SetupGated,
		availableipaddress.SetupGated,
		availableprefix.SetupGated,
		availablevlan.SetupGated,
		cable.SetupGated,
		cablebundle.SetupGated,
		circuit.SetupGated,
		circuitgroup.SetupGated,
		circuitgroupassignment.SetupGated,
		circuitprovider.SetupGated,
		circuitprovideraccount.SetupGated,
		circuitprovidernetwork.SetupGated,
		circuittermination.SetupGated,
		circuittype.SetupGated,
		cluster.SetupGated,
		clustergroup.SetupGated,
		clustertype.SetupGated,
		configcontext.SetupGated,
		configcontextprofile.SetupGated,
		configtemplate.SetupGated,
		consoleporttemplate.SetupGated,
		consoleserverporttemplate.SetupGated,
		contact.SetupGated,
		contactassignment.SetupGated,
		contactgroup.SetupGated,
		contactrole.SetupGated,
		customfield.SetupGated,
		customfieldchoiceset.SetupGated,
		customlink.SetupGated,
		datasource.SetupGated,
		device.SetupGated,
		devicebay.SetupGated,
		devicebaytemplate.SetupGated,
		deviceconsoleport.SetupGated,
		deviceconsoleserverport.SetupGated,
		devicefrontport.SetupGated,
		deviceinterface.SetupGated,
		deviceinterfaceprimarymacaddress.SetupGated,
		devicemodulebay.SetupGated,
		deviceoobip.SetupGated,
		devicepoweroutlet.SetupGated,
		devicepowerport.SetupGated,
		devicerearport.SetupGated,
		devicerole.SetupGated,
		devicetag.SetupGated,
		devicetype.SetupGated,
		eventrule.SetupGated,
		exporttemplate.SetupGated,
		fhrpgroup.SetupGated,
		fhrpgroupassignment.SetupGated,
		frontporttemplate.SetupGated,
		group.SetupGated,
		ikepolicy.SetupGated,
		ikeproposal.SetupGated,
		interfacetemplate.SetupGated,
		inventoryitem.SetupGated,
		inventoryitemrole.SetupGated,
		inventoryitemtemplate.SetupGated,
		ipaddress.SetupGated,
		ipamrole.SetupGated,
		iprange.SetupGated,
		ipsecpolicy.SetupGated,
		ipsecprofile.SetupGated,
		ipsecproposal.SetupGated,
		l2vpn.SetupGated,
		l2vpntermination.SetupGated,
		location.SetupGated,
		macaddress.SetupGated,
		manufacturer.SetupGated,
		module.SetupGated,
		modulebaytemplate.SetupGated,
		moduletype.SetupGated,
		moduletypeprofile.SetupGated,
		notificationgroup.SetupGated,
		owner.SetupGated,
		ownergroup.SetupGated,
		permission.SetupGated,
		platform.SetupGated,
		powerfeed.SetupGated,
		poweroutlettemplate.SetupGated,
		powerpanel.SetupGated,
		powerporttemplate.SetupGated,
		prefix.SetupGated,
		primaryip.SetupGated,
		rack.SetupGated,
		rackgroup.SetupGated,
		rackreservation.SetupGated,
		rackrole.SetupGated,
		racktype.SetupGated,
		rearporttemplate.SetupGated,
		region.SetupGated,
		rir.SetupGated,
		routetarget.SetupGated,
		service.SetupGated,
		servicetemplate.SetupGated,
		site.SetupGated,
		sitegroup.SetupGated,
		tag.SetupGated,
		tenant.SetupGated,
		tenantgroup.SetupGated,
		token.SetupGated,
		user.SetupGated,
		virtualchassis.SetupGated,
		virtualchassismaster.SetupGated,
		virtualcircuit.SetupGated,
		virtualcircuittermination.SetupGated,
		virtualcircuittype.SetupGated,
		virtualdevicecontext.SetupGated,
		virtualdisk.SetupGated,
		virtualmachine.SetupGated,
		virtualmachineinterface.SetupGated,
		virtualmachineinterfaceprimarymacaddress.SetupGated,
		virtualmachinetype.SetupGated,
		vlan.SetupGated,
		vlangroup.SetupGated,
		vlantranslationpolicy.SetupGated,
		vlantranslationrule.SetupGated,
		vpntunnel.SetupGated,
		vpntunnelgroup.SetupGated,
		vpntunneltermination.SetupGated,
		vrf.SetupGated,
		webhook.SetupGated,
		wirelesslan.SetupGated,
		wirelesslangroup.SetupGated,
		wirelesslink.SetupGated,
		providerconfig.SetupGated,
	} {
		if err := setup(mgr, o); err != nil {
			return err
		}
	}
	return nil
}

// SetupWebhookWithManager registers conversion webhooks for all resource kinds in the group.
func SetupWebhookWithManager(mgr ctrl.Manager) error {
	for _, setup := range []func(ctrl.Manager) error{
		aggregate.SetupWebhookWithManager,
		asn.SetupWebhookWithManager,
		asnrange.SetupWebhookWithManager,
		availableasn.SetupWebhookWithManager,
		availableipaddress.SetupWebhookWithManager,
		availableprefix.SetupWebhookWithManager,
		availablevlan.SetupWebhookWithManager,
		cable.SetupWebhookWithManager,
		cablebundle.SetupWebhookWithManager,
		circuit.SetupWebhookWithManager,
		circuitgroup.SetupWebhookWithManager,
		circuitgroupassignment.SetupWebhookWithManager,
		circuitprovider.SetupWebhookWithManager,
		circuitprovideraccount.SetupWebhookWithManager,
		circuitprovidernetwork.SetupWebhookWithManager,
		circuittermination.SetupWebhookWithManager,
		circuittype.SetupWebhookWithManager,
		cluster.SetupWebhookWithManager,
		clustergroup.SetupWebhookWithManager,
		clustertype.SetupWebhookWithManager,
		configcontext.SetupWebhookWithManager,
		configcontextprofile.SetupWebhookWithManager,
		configtemplate.SetupWebhookWithManager,
		consoleporttemplate.SetupWebhookWithManager,
		consoleserverporttemplate.SetupWebhookWithManager,
		contact.SetupWebhookWithManager,
		contactassignment.SetupWebhookWithManager,
		contactgroup.SetupWebhookWithManager,
		contactrole.SetupWebhookWithManager,
		customfield.SetupWebhookWithManager,
		customfieldchoiceset.SetupWebhookWithManager,
		customlink.SetupWebhookWithManager,
		datasource.SetupWebhookWithManager,
		device.SetupWebhookWithManager,
		devicebay.SetupWebhookWithManager,
		devicebaytemplate.SetupWebhookWithManager,
		deviceconsoleport.SetupWebhookWithManager,
		deviceconsoleserverport.SetupWebhookWithManager,
		devicefrontport.SetupWebhookWithManager,
		deviceinterface.SetupWebhookWithManager,
		deviceinterfaceprimarymacaddress.SetupWebhookWithManager,
		devicemodulebay.SetupWebhookWithManager,
		deviceoobip.SetupWebhookWithManager,
		devicepoweroutlet.SetupWebhookWithManager,
		devicepowerport.SetupWebhookWithManager,
		devicerearport.SetupWebhookWithManager,
		devicerole.SetupWebhookWithManager,
		devicetag.SetupWebhookWithManager,
		devicetype.SetupWebhookWithManager,
		eventrule.SetupWebhookWithManager,
		exporttemplate.SetupWebhookWithManager,
		fhrpgroup.SetupWebhookWithManager,
		fhrpgroupassignment.SetupWebhookWithManager,
		frontporttemplate.SetupWebhookWithManager,
		group.SetupWebhookWithManager,
		ikepolicy.SetupWebhookWithManager,
		ikeproposal.SetupWebhookWithManager,
		interfacetemplate.SetupWebhookWithManager,
		inventoryitem.SetupWebhookWithManager,
		inventoryitemrole.SetupWebhookWithManager,
		inventoryitemtemplate.SetupWebhookWithManager,
		ipaddress.SetupWebhookWithManager,
		ipamrole.SetupWebhookWithManager,
		iprange.SetupWebhookWithManager,
		ipsecpolicy.SetupWebhookWithManager,
		ipsecprofile.SetupWebhookWithManager,
		ipsecproposal.SetupWebhookWithManager,
		l2vpn.SetupWebhookWithManager,
		l2vpntermination.SetupWebhookWithManager,
		location.SetupWebhookWithManager,
		macaddress.SetupWebhookWithManager,
		manufacturer.SetupWebhookWithManager,
		module.SetupWebhookWithManager,
		modulebaytemplate.SetupWebhookWithManager,
		moduletype.SetupWebhookWithManager,
		moduletypeprofile.SetupWebhookWithManager,
		notificationgroup.SetupWebhookWithManager,
		owner.SetupWebhookWithManager,
		ownergroup.SetupWebhookWithManager,
		permission.SetupWebhookWithManager,
		platform.SetupWebhookWithManager,
		powerfeed.SetupWebhookWithManager,
		poweroutlettemplate.SetupWebhookWithManager,
		powerpanel.SetupWebhookWithManager,
		powerporttemplate.SetupWebhookWithManager,
		prefix.SetupWebhookWithManager,
		primaryip.SetupWebhookWithManager,
		rack.SetupWebhookWithManager,
		rackgroup.SetupWebhookWithManager,
		rackreservation.SetupWebhookWithManager,
		rackrole.SetupWebhookWithManager,
		racktype.SetupWebhookWithManager,
		rearporttemplate.SetupWebhookWithManager,
		region.SetupWebhookWithManager,
		rir.SetupWebhookWithManager,
		routetarget.SetupWebhookWithManager,
		service.SetupWebhookWithManager,
		servicetemplate.SetupWebhookWithManager,
		site.SetupWebhookWithManager,
		sitegroup.SetupWebhookWithManager,
		tag.SetupWebhookWithManager,
		tenant.SetupWebhookWithManager,
		tenantgroup.SetupWebhookWithManager,
		token.SetupWebhookWithManager,
		user.SetupWebhookWithManager,
		virtualchassis.SetupWebhookWithManager,
		virtualchassismaster.SetupWebhookWithManager,
		virtualcircuit.SetupWebhookWithManager,
		virtualcircuittermination.SetupWebhookWithManager,
		virtualcircuittype.SetupWebhookWithManager,
		virtualdevicecontext.SetupWebhookWithManager,
		virtualdisk.SetupWebhookWithManager,
		virtualmachine.SetupWebhookWithManager,
		virtualmachineinterface.SetupWebhookWithManager,
		virtualmachineinterfaceprimarymacaddress.SetupWebhookWithManager,
		virtualmachinetype.SetupWebhookWithManager,
		vlan.SetupWebhookWithManager,
		vlangroup.SetupWebhookWithManager,
		vlantranslationpolicy.SetupWebhookWithManager,
		vlantranslationrule.SetupWebhookWithManager,
		vpntunnel.SetupWebhookWithManager,
		vpntunnelgroup.SetupWebhookWithManager,
		vpntunneltermination.SetupWebhookWithManager,
		vrf.SetupWebhookWithManager,
		webhook.SetupWebhookWithManager,
		wirelesslan.SetupWebhookWithManager,
		wirelesslangroup.SetupWebhookWithManager,
		wirelesslink.SetupWebhookWithManager,
		providerconfig.SetupWebhookWithManager,
	} {
		if err := setup(mgr); err != nil {
			return err
		}
	}
	return nil
}
